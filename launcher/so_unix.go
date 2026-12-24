//go:build unix

package main

import (
	"errors"
	"os/exec"
	"runtime"
)

const puedeElevar = false

func abrir(url string) error {
	p := "xdg-open"
	if runtime.GOOS == "darwin" {
		p = "open"
	}
	return exec.Command(p, url).Run()
}

var elevar = func(string) error { return errors.New("no") }
