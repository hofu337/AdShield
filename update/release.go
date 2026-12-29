// Package update checks official releases separately from administrator-initiated upgrades.
package update

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	api         = "https://api.github.com/repos/hofu337/AdShield/releases"
	downloads   = "https://github.com/hofu337/AdShield/releases/download/"
	manifest    = "SHA256SUMS"
	maxArchive  = 64 << 20
	maxManifest = 128 << 10
)

type Info struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
}

type asset struct {
	Name   string
	Size   int64
	State  string
	Digest string
	URL    string `json:"browser_download_url"`
}
type release struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []asset
}

func newer(a, b string) (bool, error) {
	var keys [2][3]uint64
	for i, tag := range []string{a, b} {
		fields := strings.SplitN(tag, ".", 4)
		if len(fields) != 3 {
			return false, errors.New("版本号必须为三段纯数字")
		}
		for j, s := range fields {
			v, err := strconv.ParseUint(s, 10, 32)
			if err != nil || s != strconv.FormatUint(v, 10) {
				return false, errors.New("版本号格式无效")
			}
			keys[i][j] = v
		}
	}
	for i, v := range keys[0] {
		if v != keys[1][i] {
			return v > keys[1][i], nil
		}
	}
	return false, nil
}

func archiveName(tag string) string { return "adshield-" + tag + "-linux-arm64.tar.gz" }

func validHash(s string) bool {
	if len(s) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func (r release) file(name string, max int64) (asset, error) {
	var a asset
	count := 0
	for _, item := range r.Assets {
		if item.Name == name {
			a = item
			count++
		}
	}
	digest, ok := strings.CutPrefix(a.Digest, "sha256:")
	if count != 1 || !ok || !validHash(digest) || a.Size < 1 || a.Size > max ||
		a.State != "uploaded" || a.URL != downloads+r.Tag+"/"+name {
		return asset{}, fmt.Errorf("发行附件 %s 缺失、重复或元数据无效", name)
	}
	a.Digest = strings.ToLower(digest)
	return a, nil
}

func client() *http.Client {
	return &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) < 4 && r.URL.Scheme == "https" && r.URL.User == nil && via[0].URL.Host == "github.com" {
			switch r.URL.Host {
			case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
				return nil
			}
		}
		return errors.New("拒绝非官方发行地址")
	}}
}

func get(ctx context.Context, c *http.Client, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AdShield-Release")
	req.Header.Set("Accept-Encoding", "identity")
	res, err := c.Do(req)
	if err != nil {
		return nil, errors.New("无法连接 GitHub，请检查网络、系统时间与证书")
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("GitHub 请求失败（HTTP %d）", res.StatusCode)
	}
	return res.Body, nil
}

func discover(ctx context.Context, c *http.Client, current string) (Info, release, error) {
	info := Info{Current: current}
	var best release
	if _, err := newer(current, current); err != nil {
		return info, best, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for page := 1; page <= 10; page++ {
		body, err := get(ctx, c, fmt.Sprintf("%s?per_page=30&page=%d", api, page))
		if err != nil {
			return info, best, err
		}
		var rows []release
		err = json.NewDecoder(io.LimitReader(body, 8<<20)).Decode(&rows)
		body.Close()
		if err != nil {
			return info, best, errors.New("无法识别 GitHub 发行列表")
		}
		for _, r := range rows {
			if r.Draft || r.Prerelease {
				continue
			}
			greater, err := newer(r.Tag, cmp.Or(best.Tag, r.Tag))
			if err == nil && (best.Tag == "" || greater) {
				best = r
			}
		}
		if len(rows) < 30 {
			break
		}
		if page == 10 {
			return info, best, errors.New("发行列表过长，未能核实最新版本")
		}
	}
	if best.Tag == "" {
		return info, best, errors.New("尚无纯数字正式发行版")
	}
	info.Latest = best.Tag
	if greater, _ := newer(best.Tag, current); greater {
		if _, err := best.file(archiveName(best.Tag), maxArchive); err != nil {
			return info, best, err
		}
		if _, err := best.file(manifest, maxManifest); err != nil {
			return info, best, err
		}
		info.Available = true
	}
	return info, best, nil
}

// Check fetches metadata only; it never downloads or installs a package.
func Check(ctx context.Context, current string) (Info, error) {
	info, _, err := discover(ctx, client(), current)
	return info, err
}

func checksum(r io.Reader, name string) (string, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxManifest+1))
	if err != nil || len(raw) > maxManifest {
		return "", errors.New("校验清单读取失败或过大")
	}
	var digest string
	for _, line := range strings.Split(string(raw), "\n") {
		cols := strings.Fields(line)
		if len(cols) == 0 {
			continue
		}
		if len(cols) != 2 || !validHash(cols[0]) {
			return "", errors.New("校验清单格式错误")
		}
		if strings.TrimPrefix(strings.TrimPrefix(cols[1], "*"), "./") == name {
			if digest != "" {
				return "", errors.New("校验清单存在重复条目")
			}
			digest = strings.ToLower(cols[0])
		}
	}
	if digest == "" {
		return "", errors.New("校验清单不包含目标安装包")
	}
	return digest, nil
}

func download(ctx context.Context, c *http.Client, a asset, dst io.Writer) error {
	body, err := get(ctx, c, a.URL)
	if err != nil {
		return err
	}
	defer body.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(body, a.Size+1))
	if err != nil || n != a.Size || hex.EncodeToString(h.Sum(nil)) != a.Digest {
		return fmt.Errorf("%s 下载长度或 SHA-256 校验失败", a.Name)
	}
	return nil
}

// Install re-checks the exact version confirmed by the administrator.
func Install(ctx context.Context, current, confirmed string, target Target) (string, error) {
	return install(ctx, client(), current, confirmed, target)
}

func install(ctx context.Context, c *http.Client, current, confirmed string, target Target) (string, error) {
	if ok, _ := newer(confirmed, current); !ok {
		return "", errors.New("请明确确认较新的纯数字版本")
	}
	info, r, err := discover(ctx, c, current)
	if err != nil {
		return "", err
	}
	if !info.Available || info.Latest != confirmed {
		return "", errors.New("最新版本已变化，请重新检查并确认")
	}
	// Both entries were validated by discover; the manifest and API must agree.
	sums, _ := r.file(manifest, maxManifest)
	pkg, _ := r.file(archiveName(confirmed), maxArchive)
	var b strings.Builder
	if err = download(ctx, c, sums, &b); err != nil {
		return "", err
	}
	digest, err := checksum(strings.NewReader(b.String()), pkg.Name)
	if err != nil || digest != pkg.Digest {
		return "", errors.New("SHA-256 清单与发行摘要不一致，已停止更新")
	}
	f, err := os.CreateTemp("", ".adshield-download-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err = download(ctx, c, pkg, f); err != nil {
		return "", err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return target.apply(ctx, current, confirmed, f, verifyVersion)
}

// Local accepts only a trusted administrator-supplied archive and manifest.
// Copy verified bytes into a private file so an input change cannot race extraction.
func Local(ctx context.Context, current, confirmed, archive, sums string, target Target) (string, error) {
	name := archiveName(confirmed)
	if ok, _ := newer(confirmed, current); !ok || filepath.Base(archive) != name || filepath.Base(sums) != manifest {
		return "", errors.New("请核对版本、ARM64 归档与 SHA256SUMS 的名称")
	}
	list, err := openRegular(sums)
	if err != nil {
		return "", err
	}
	digest, err := checksum(list, name)
	list.Close()
	if err != nil {
		return "", err
	}
	src, err := openRegular(archive)
	if err != nil {
		return "", err
	}
	defer src.Close()
	f, err := os.CreateTemp("", ".adshield-download-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(src, maxArchive+1))
	if err != nil || n > maxArchive || hex.EncodeToString(h.Sum(nil)) != digest {
		return "", errors.New("本地归档长度或 SHA-256 校验失败")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return target.apply(ctx, current, confirmed, f, verifyVersion)
}
