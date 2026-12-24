package nucleo

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

var k32 = syscall.NewLazyDLL("kernel32.dll")

// Libre devuelve los bytes libres, o -1 si no se puede saber.
func Libre(dir string) int64 {
	p, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return -1
	}
	var n uint64
	if r, _, _ := k32.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&n)), 0, 0); r == 0 {
		return -1
	}
	return int64(n)
}

func EmuladorAbierto() bool {
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(h, &e); err == nil; err = syscall.Process32Next(h, &e) {
		if strings.HasPrefix(strings.ToLower(syscall.UTF16ToString(e.ExeFile[:])), "vita3k") {
			return true
		}
	}
	return false
}

// Ocupado comprueba si otro programa tiene cogido el archivo.
func Ocupado(f string) error {
	p, err := syscall.UTF16PtrFromString(f)
	if err != nil {
		return err
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return err
	}
	return syscall.CloseHandle(h)
}

func enUso(err error) bool {
	return errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.Errno(33))
}
func lleno(err error) bool {
	return errors.Is(err, syscall.Errno(112)) || errors.Is(err, syscall.Errno(39))
}

// fija dice si es un disco del equipo (no red, DVD ni unidad vacía).
func fija(r string) bool {
	p, _ := syscall.UTF16PtrFromString(r)
	t, _, _ := k32.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(p)))
	return t == 3
}
