package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const oldTag = "0.3.0"
const nextTag = "0.3.1"

func TestVersionOrder(t *testing.T) {
	for _, v := range []struct {
		a, b    string
		greater bool
	}{
		{"0.3.10", "0.3.9", true}, {"0.4.0", "0.3.10", true}, {"1.0.0", "0.4.0", true},
		{"0.3.0", "0.3.0", false}, {"0.3.0", "0.3.1", false},
	} {
		if ok, err := newer(v.a, v.b); err != nil || ok != v.greater {
			t.Fatalf("%+v: %v %v", v, ok, err)
		}
	}
	for _, bad := range []string{"", "0.3", "v0.3.1", "0.3.1-r1", "0.3.-1", "0.3.01", "+1.2.3", "1.2.3.4", "1.2.4294967296", "1.2.3/../x"} {
		if _, err := newer(bad, oldTag); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func sha(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func testAsset(name string, data []byte) asset {
	return asset{Name: name, Size: int64(len(data)), State: "uploaded", Digest: "sha256:" + sha(data), URL: downloads + nextTag + "/" + name}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func fakeClient(t *testing.T, mutate func(*release), pkg, sums []byte) (*http.Client, *int) {
	t.Helper()
	r := release{Tag: nextTag, Assets: []asset{testAsset(archiveName(nextTag), pkg), testAsset(manifest, sums)}}
	if mutate != nil {
		mutate(&r)
	}
	rows := []release{{Tag: "0.9.0", Draft: true}, {Tag: "7.7.7", Prerelease: true}, {Tag: "v0.9.1"}, r, {Tag: oldTag}}
	raw, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	requests := 0
	c := client()
	c.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		requests++
		var data []byte
		switch req.URL.String() {
		case api + "?per_page=30&page=1":
			data = raw
		case downloads + nextTag + "/" + manifest:
			data = sums
		case downloads + nextTag + "/" + archiveName(nextTag):
			data = pkg
		default:
			t.Fatalf("unexpected request %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	return c, &requests
}

func TestDiscoverOnlyMetadata(t *testing.T) {
	c, calls := fakeClient(t, nil, []byte("pkg"), []byte("manifest"))
	info, _, err := discover(t.Context(), c, oldTag)
	if err != nil || !info.Available || info.Latest != nextTag || *calls != 1 {
		t.Fatal(info, err, *calls)
	}
	info, _, err = discover(t.Context(), c, nextTag)
	if err != nil || info.Available || *calls != 2 {
		t.Fatal(info, err, *calls)
	}
	for _, v := range []string{"", oldTag, "0.3.2"} {
		if _, err = install(t.Context(), c, oldTag, v, Target{}); err == nil {
			t.Fatalf("unexpected confirmation %s", v)
		}
	}
	if *calls != 3 {
		t.Fatal("unexpected download", *calls)
	}
	for _, mutate := range []func(*release){
		func(r *release) { r.Assets[0].Name = "adshield-" + nextTag + "-other.tar.gz" },
		func(r *release) { r.Assets = append(r.Assets, r.Assets[0]) },
		func(r *release) { r.Assets[0].URL = "https://example.org/elsewhere" },
		func(r *release) { r.Assets[1].Digest = "" },
		func(r *release) { r.Assets[0].Size = maxArchive + 1 },
		func(r *release) { r.Assets[1].State = "uploading" },
	} {
		c, calls := fakeClient(t, mutate, []byte("pkg"), []byte("manifest"))
		info, _, err = discover(t.Context(), c, oldTag)
		if err == nil || info.Available || *calls != 1 {
			t.Fatal("incompatible assets advertised", info, err, *calls)
		}
	}
}

func TestVerifyBeforeInstall(t *testing.T) {
	pkg := []byte("test package")
	sum := sha(pkg) + "  " + archiveName(nextTag) + "\n"
	bad := strings.Repeat("a", 64)
	for _, tc := range []struct {
		label, sums string
		mutate      func(*release)
		want        int
	}{
		{"cross-check", bad + "  " + archiveName(nextTag) + "\n", nil, 2},
		{"duplicate", sum + sum, nil, 2},
		{"corrupt manifest", sum, func(r *release) { r.Assets[1].Digest = "sha256:" + bad }, 2},
		{"short response", sum, func(r *release) { r.Assets[0].Size++ }, 3},
		{"long response", sum, func(r *release) { r.Assets[0].Size-- }, 3},
		{"corrupt package", bad + "  " + archiveName(nextTag) + "\n", func(r *release) { r.Assets[0].Digest = "sha256:" + bad }, 3},
	} {
		t.Run(tc.label, func(t *testing.T) {
			c, calls := fakeClient(t, tc.mutate, pkg, []byte(tc.sums))
			backup, err := install(t.Context(), c, oldTag, nextTag, Target{})
			if err == nil || !strings.Contains(err.Error(), "校验") && !strings.Contains(err.Error(), "SHA-256") || backup != "" || *calls != tc.want {
				t.Fatal(err, *calls)
			}
		})
	}
}

func TestLocalRejectsTamper(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, archiveName(nextTag))
	sums := filepath.Join(dir, manifest)
	write(t, archive, []byte("tampered"))
	write(t, sums, []byte(sha([]byte("pkg"))+"  "+archiveName(nextTag)+"\n"))
	if _, err := Local(t.Context(), oldTag, nextTag, archive, sums, Target{}); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatal(err)
	}
}

// Minimal ELF fixture. Never execute test bytes on the host.
func armELF(t *testing.T, machine elf.Machine) []byte {
	var data bytes.Buffer
	h := elf.Header64{Type: uint16(elf.ET_EXEC), Machine: uint16(machine), Version: 1, Ehsize: 64, Phoff: 64, Phentsize: 56, Phnum: 1, Shentsize: 64}
	copy(h.Ident[:], "\x7fELF\x02\x01\x01")
	load := elf.Prog64{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_X), Filesz: 120, Memsz: 120}
	for _, v := range []any{h, load} {
		if err := binary.Write(&data, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	return data.Bytes()
}

func pack(t *testing.T, program []byte, names ...string) []byte {
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	tarw := tar.NewWriter(z)
	for _, n := range names {
		if err := tarw.WriteHeader(&tar.Header{Name: n, Size: int64(len(program)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tarw.Write(program); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractOnlyStaticARM64(t *testing.T) {
	program := armELF(t, elf.EM_AARCH64)
	accepted := pack(t, program, "./adshield", "block.txt", "allow.txt")
	dir := t.TempDir()
	dest := filepath.Join(dir, "new")
	if err := extract(bytes.NewReader(accepted), dest); err != nil {
		t.Fatal(err)
	}
	check(t, dest, program)
	if _, err := os.Stat(filepath.Join(dir, "block.txt")); !os.IsNotExist(err) {
		t.Fatal("config extracted")
	}
	dyn := bytes.Clone(program)
	binary.LittleEndian.PutUint32(dyn[64:], uint32(elf.PT_INTERP))
	for i, bad := range [][]byte{
		pack(t, program, "adshield", "./adshield"), pack(t, program, "../adshield"),
		pack(t, program, "subdir/adshield"), pack(t, []byte("dummy"), "adshield"),
		pack(t, armELF(t, elf.EM_NONE), "adshield"), pack(t, dyn, "adshield"),
		accepted[:len(accepted)-2],
	} {
		if err := extract(bytes.NewReader(bad), filepath.Join(t.TempDir(), "new")); err == nil {
			t.Fatalf("accepted bad archive %d", i)
		}
	}
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func check(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("bad contents %s %v", path, err)
	}
}

func TestBackupRestartHealthAndRollback(t *testing.T) {
	old, newBin := []byte("previous"), armELF(t, elf.EM_AARCH64)
	pkg := pack(t, newBin, "adshield", "block.txt")
	for _, fault := range []string{"success", "stop", "rename", "restart", "health", "recovery", "version", "special file"} {
		t.Run(fault, func(t *testing.T) {
			dir := t.TempDir()
			target := Target{Binary: filepath.Join(dir, "adshield"), ConfigDir: filepath.Join(dir, "live"), BackupDir: filepath.Join(dir, "backups")}
			if err := os.MkdirAll(filepath.Join(target.ConfigDir, "sub"), 0700); err != nil {
				t.Fatal(err)
			}
			write(t, target.Binary, old)
			for _, name := range []string{"allow.txt", "block.txt", "adshield.conf", "sub/extra"} {
				write(t, filepath.Join(target.ConfigDir, name), []byte(name))
			}
			if fault == "special file" {
				if err := os.Symlink(target.Binary, filepath.Join(target.ConfigDir, "broken")); err != nil {
					t.Fatal(err)
				}
			}
			var calls []string
			failure := errors.New("injected")
			target.Stop = func() error {
				calls = append(calls, "stop")
				check(t, target.Binary, old)
				dirs, _ := filepath.Glob(filepath.Join(target.BackupDir, "*.bak"))
				if len(dirs) != 1 {
					t.Fatal("stopped before snapshot")
				}
				check(t, filepath.Join(dirs[0], "adshield"), old)
				if fault == "stop" {
					return failure
				}
				if fault == "rename" {
					next, _ := filepath.Glob(filepath.Join(dir, ".adshield-update-*", "next"))
					if len(next) != 1 {
						t.Fatal("missing prepared program")
					}
					if err := os.Remove(next[0]); err != nil {
						t.Fatal(err)
					}
				}
				return nil
			}
			target.Restart = func() error {
				calls = append(calls, "start")
				if fault == "restart" && len(calls) == 2 {
					return failure
				}
				return nil
			}
			target.Health = func(v string) error {
				calls = append(calls, v)
				if v == nextTag {
					check(t, target.Binary, newBin)
				} else {
					check(t, target.Binary, old)
				}
				if fault == "recovery" || fault == "health" && v == nextTag {
					return failure
				}
				return nil
			}
			backup, err := target.apply(t.Context(), oldTag, nextTag, bytes.NewReader(pkg), func(ctx context.Context, path, want string) error {
				if want == nextTag {
					check(t, path, newBin)
				} else {
					check(t, path, old)
				}
				if fault == "version" {
					return failure
				}
				return nil
			})
			if (err == nil) != (fault == "success") {
				t.Fatal("wrong status", err)
			}
			if fault == "success" {
				check(t, target.Binary, newBin)
			} else {
				check(t, target.Binary, old)
			}
			if fault == "special file" || fault == "version" {
				if backup != "" || len(calls) != 0 {
					t.Fatal("preflight failure stopped service", calls)
				}
				return
			}
			for _, name := range []string{"allow.txt", "block.txt", "adshield.conf", "sub/extra"} {
				check(t, filepath.Join(target.ConfigDir, name), []byte(name))
				check(t, filepath.Join(backup, "config", name), []byte(name))
			}
			check(t, filepath.Join(backup, "adshield"), old)
			want := []string{"stop", "start"}
			switch fault {
			case "stop", "rename":
				want = append(want, oldTag)
			case "restart":
				want = append(want, "start", oldTag)
			case "success":
				want = append(want, nextTag)
			default:
				want = append(want, nextTag, "start", oldTag)
			}
			if !reflect.DeepEqual(calls, want) {
				t.Fatal(calls, want)
			}
			if fault == "recovery" && !strings.Contains(err.Error(), "原程序重启异常") {
				t.Fatal("failed recovery reported as success")
			}
		})
	}
}
