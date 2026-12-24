//go:build unix

package nucleo

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

// Libre devuelve los bytes libres, o -1 si no se puede saber.
func Libre(dir string) int64 {
	var s syscall.Statfs_t
	if syscall.Statfs(dir, &s) != nil {
		return -1
	}
	return int64(s.Bavail) * int64(s.Bsize)
}

func EmuladorAbierto() bool {
	if runtime.GOOS == "darwin" {
		return exec.Command("pgrep", "-ix", "vita3k").Run() == nil
	}
	l, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, f := range l {
		b, _ := os.ReadFile(f)
		if strings.HasPrefix(strings.ToLower(string(b)), "vita3k") {
			return true
		}
	}
	return false
}

func Ocupado(string) error { return nil }

func enUso(err error) bool { return errors.Is(err, syscall.EBUSY) || errors.Is(err, syscall.ETXTBSY) }
func lleno(err error) bool { return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) }

func fija(string) bool { return false }
