package engine

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

const hgzCDN = "https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/wildcard/"

// Never forward custom subscription paths or credentials to another origin.
func trustedMirror(addr string) bool {
	switch addr {
	case hgzCDN + "light-onlydomains.txt", hgzCDN + "multi-onlydomains.txt", hgzCDN + "pro-onlydomains.txt", hgzCDN + "tif.mini-onlydomains.txt", hgzCDN + "nsfw-onlydomains.txt":
		return true
	}
	return false
}

var errFeedAddress = errors.New("no permitted subscription address")

type feedHTTPError int

func (e feedHTTPError) Error() string { return fmt.Sprintf("HTTP %d", e) }

// Do not log URL, query string, request headers, local paths or response body.
func feedFailure(err error) string {
	var lookup *net.DNSError
	var cert *tls.CertificateVerificationError
	var status feedHTTPError
	var disk *os.PathError
	var transport net.Error
	switch {
	case errors.As(err, &lookup):
		return "域名解析失败，请检查设备的 DNS 和外网连接"
	case errors.As(err, &cert):
		return "证书验证失败，请检查设备时间和根证书"
	case errors.As(err, &status):
		return status.Error()
	case errors.Is(err, errFeedAddress):
		return "订阅地址指向受限网络，已拒绝连接"
	case errors.Is(err, errRuleBudget):
		return "内存不足，稍后重试或选择较小规则库"
	case errors.As(err, &disk):
		return "无法保存规则，请检查磁盘空间和权限"
	case errors.Is(err, invalid):
		return "规则为空、内容异常或校验失败"
	case errors.As(err, &transport) && transport.Timeout():
		return "下载超时，请检查网络连接"
	default:
		return "无法连接订阅源，请检查外网连接"
	}
}

func (e *Engine) fetchTier(f feed, tier feedTier) error {
	if f.ID == "hagezi" && f.URL == hgz && tier.name != "" {
		mirror := strings.Replace(tier.url, hgzBase, hgzCDN, 1)
		if !trustedMirror(mirror) {
			return invalid
		}
		err := e.fetchFrom(f, tier, mirror)
		if err == nil || e.ctx.Err() != nil {
			return err
		}
		var status feedHTTPError
		var network net.Error
		if !errors.As(err, &status) && !errors.As(err, &network) && !errors.Is(err, errFeedAddress) {
			return err
		}
	}
	return e.fetchFrom(f, tier, tier.url)
}
