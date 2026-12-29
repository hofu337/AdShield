package update

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"debug/elf"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Target is supplied by the local service manager, never by web requests.
// BackupDir must be a private directory outside ConfigDir. Restart and Health
// must be bounded and must work even if the initiating request disconnects.
type Target struct {
	Binary, ConfigDir, BackupDir string
	Stop, Restart                func() error
	Health                       func(expected string) error
}

func openRegular(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("拒绝读取非常规文件")
	}
	return f, nil
}

// An existing destination, even a symlink, is never followed or overwritten.
func copyNew(dst string, r io.Reader, mode os.FileMode) error {
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err = io.Copy(f, r); err == nil {
		// The privileged installer may use a restrictive umask; the daemon
		// still needs to execute its binary after dropping privileges.
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

func extract(src io.Reader, dst string) error {
	gz, err := gzip.NewReader(src)
	if err != nil {
		return errors.New("安装包不是有效的压缩文件")
	}
	defer gz.Close()
	limited := &io.LimitedReader{R: gz, N: 128 << 20}
	tr := tar.NewReader(limited)
	found := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New("安装包内容损坏")
		}
		name := strings.TrimPrefix(h.Name, "./")
		if !filepath.IsLocal(h.Name) || (h.Typeflag != tar.TypeDir && h.Typeflag != tar.TypeReg) {
			return errors.New("不接受安装包中的链接、特殊文件或越界路径")
		}
		if name != "adshield" {
			continue
		}
		if found || h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > maxArchive {
			return errors.New("安装包中的主程序重复或大小无效")
		}
		if err = copyNew(dst, tr, 0755); err != nil {
			return err
		}
		found = true
	}
	if _, err = io.Copy(io.Discard, limited); err != nil || limited.N == 0 || !found {
		return errors.New("安装包损坏、过大或缺少主程序")
	}
	f, err := elf.Open(dst)
	if err != nil {
		return errors.New("无法识别主程序格式")
	}
	defer f.Close()
	if f.Machine != elf.EM_AARCH64 || f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Type != elf.ET_EXEC ||
		(f.OSABI != elf.ELFOSABI_NONE && f.OSABI != elf.ELFOSABI_LINUX) {
		return errors.New("安装包需要 ARM64 可执行文件")
	}
	executable := false
	for _, seg := range f.Progs {
		switch seg.Type {
		case elf.PT_INTERP, elf.PT_DYNAMIC:
			return errors.New("主程序必须静态链接")
		case elf.PT_LOAD:
			if seg.Flags&elf.PF_X != 0 && f.Entry >= seg.Vaddr && f.Entry-seg.Vaddr < seg.Filesz {
				executable = true
			}
		}
	}
	if !executable {
		return errors.New("主程序入口无效")
	}
	return nil
}

func verifyVersion(ctx context.Context, binary, expected string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-version")
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != "AdShield "+expected {
		return fmt.Errorf("程序不能运行或版本与 %s 不符", expected)
	}
	return nil
}

// Refuse symlinks and special files. Do not copy external data if an entry in
// the unprivileged configuration directory changes during the snapshot.
func snapshot(dir, dst string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		to := filepath.Join(dst, path)
		if d.IsDir() {
			return os.Mkdir(to, 0700)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("无法备份特殊配置文件 %s", path)
		}
		before, err := root.Lstat(path)
		if err != nil {
			return err
		}
		f, err := root.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() || !os.SameFile(before, info) {
			return errors.New("配置文件在备份时发生了变化")
		}
		if err = copyNew(to, f, 0600); err != nil {
			return err
		}
		after, err := root.Lstat(path)
		if err != nil || !os.SameFile(info, after) || info.Size() != after.Size() || !info.ModTime().Equal(after.ModTime()) {
			return errors.New("配置文件在备份时发生了变化")
		}
		return nil
	})
}

func (t Target) backup() (string, error) {
	dir := filepath.Join(t.BackupDir, time.Now().UTC().Format("20060102T150405.000000000Z")+".bak")
	if err := os.Mkdir(dir, 0700); err != nil {
		return "", err
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.RemoveAll(dir)
		}
	}()
	old, err := openRegular(t.Binary)
	if err != nil {
		return "", err
	}
	defer old.Close()
	if err = copyNew(filepath.Join(dir, "adshield"), old, 0755); err != nil {
		return "", err
	}
	if err = snapshot(t.ConfigDir, filepath.Join(dir, "config")); err != nil {
		return "", err
	}
	complete = true
	return dir, nil
}

func (t Target) start(version string) error {
	if err := t.Restart(); err != nil {
		return fmt.Errorf("重启失败：%w", err)
	}
	if err := t.Health(version); err != nil {
		return fmt.Errorf("健康检查未通过：%w", err)
	}
	return nil
}

func owned(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}

func (t Target) apply(ctx context.Context, current, confirmed string, src io.Reader, version func(context.Context, string, string) error) (string, error) {
	if !filepath.IsAbs(t.Binary) || !filepath.IsAbs(t.ConfigDir) || !filepath.IsAbs(t.BackupDir) ||
		t.Stop == nil || t.Restart == nil || t.Health == nil {
		return "", errors.New("升级目标或服务回调无效")
	}
	config, err := os.Lstat(t.ConfigDir)
	if err != nil || !config.IsDir() {
		return "", errors.New("配置目录无效")
	}
	if rel, err := filepath.Rel(t.ConfigDir, t.BackupDir); err != nil || filepath.IsLocal(rel) {
		return "", errors.New("备份不能放在配置目录内")
	}
	if err = os.MkdirAll(t.BackupDir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(t.BackupDir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0022 != 0 || !owned(info) {
		return "", errors.New("备份目录不安全")
	}
	lock, err := os.Open(t.BackupDir)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "", errors.New("无法锁定升级目录，请检查是否有其他升级任务")
	}
	stage, err := os.MkdirTemp(filepath.Dir(t.Binary), ".adshield-update-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	next, previous := filepath.Join(stage, "next"), filepath.Join(stage, "previous")
	if err = extract(src, next); err != nil {
		return "", err
	}
	if err = version(ctx, next, confirmed); err != nil {
		return "", err
	}
	active, err := os.Lstat(t.Binary)
	if err != nil || !active.Mode().IsRegular() || active.Mode().Perm()&0022 != 0 || !owned(active) {
		return "", errors.New("原程序文件无效")
	}
	if err = version(ctx, t.Binary, current); err != nil {
		return "", err
	}

	// Reserve the old inode on the same filesystem before stopping. Even a
	// full disk after the switch does not require copying the backup again.
	if err = os.Link(t.Binary, previous); err != nil {
		return "", fmt.Errorf("无法预留原程序供回滚：%w", err)
	}
	backup, err := t.backup()
	if err != nil {
		return "", fmt.Errorf("备份失败，未停用服务：%w", err)
	}
	if err = ctx.Err(); err != nil {
		return backup, err
	}
	// Once stopped, cancellation must not interrupt restoration.
	if err = t.Stop(); err == nil {
		if err = os.Rename(next, t.Binary); err == nil {
			if err = t.start(confirmed); err == nil {
				return backup, nil
			}
			if restore := os.Rename(previous, t.Binary); restore != nil {
				return backup, fmt.Errorf("更新失败（%v），恢复原程序失败：%w，备份位于 %s", err, restore, backup)
			}
		}
	}
	if restart := t.start(current); restart != nil {
		return backup, fmt.Errorf("更新失败（%v），原程序重启异常：%w，备份位于 %s", err, restart, backup)
	}
	return backup, fmt.Errorf("更新失败，已恢复原版本并通过健康检查：%w", err)
}
