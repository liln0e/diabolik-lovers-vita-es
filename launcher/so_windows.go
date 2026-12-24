package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

const puedeElevar = true

// abrir usa una ventana sin barras de Edge o Chrome y, si no están, el navegador normal.
func abrir(url string) error {
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		for _, n := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			f := filepath.Join(os.Getenv(v), n)
			if _, err := os.Stat(f); err == nil && exec.Command(f, "--app="+url, "--window-size=1120,780").Start() == nil {
				return nil
			}
		}
	}
	return ejecutar("open", url, "")
}

func ejecutar(verbo, que, args string) error {
	p := func(s string) uintptr { q, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(q)) }
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, p(verbo), p(que), p(args), 0, 1)
	if r <= 32 {
		return errors.New("no se ha podido abrir")
	}
	return nil
}

// elevar abre el ayudante con la petición normal de Windows (UAC).
var elevar = func(url string) error {
	yo, err := os.Executable()
	if err != nil {
		return err
	}
	return ejecutar("runas", yo, `--ayudante "`+url+`"`)
}
