package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dlcastellano/nucleo"
)

func hu(b []byte) nucleo.Huella {
	s := sha256.Sum256(b)
	return nucleo.Huella{Bytes: int64(len(b)), SHA256: hex.EncodeToString(s[:])}
}

// Parche mínimo: sustituye el original por «hola».
var xdelta = []byte{0xD6, 0xC3, 0xC4, 0, 0, 0, 10, 4, 0, 4, 1, 0, 'h', 'o', 'l', 'a', 5}

func prueba(t *testing.T) (*app, string, *[]byte) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cuerpo := xdelta
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(cuerpo) }))
	t.Cleanup(s.Close)
	antes := nucleo.Origen
	nucleo.Origen = s.URL
	t.Cleanup(func() { nucleo.Origen = antes })
	data := filepath.Join(t.TempDir(), "PCSG99999", "data")
	os.MkdirAll(data, 0o755)
	os.WriteFile(filepath.Join(data, "GAME.cpk"), []byte("konnichiwa"), 0o644)
	a := nuevaApp(&nucleo.Catalogo{Formato: 1, Juegos: []nucleo.Juego{{Plataforma: "vita3k", ID: "PCSG99999", Nombre: "x",
		Archivos: []nucleo.Archivo{{Nombre: "GAME.cpk", Original: hu([]byte("konnichiwa")), Resultado: hu([]byte("hola")), Parche: nucleo.Parche{Huella: hu(xdelta), Nombre: "x.xdelta", URL: s.URL + "/x"}}}}}}, os.DirFS("web"))
	if _, err := a.servir(); err != nil {
		t.Fatal(err)
	}
	a.anadir("PCSG99999", data, true)
	return a, filepath.Join(data, "GAME.cpk"), &cuerpo
}

func TestAyudante(t *testing.T) {
	a, f, _ := prueba(t)
	antes := elevar
	defer func() { elevar = antes }()
	sale := make(chan int, 1)
	elevar = func(u string) error { go func() { sale <- ayudante(u) }(); return nil }
	m, _ := a.motor("PCSG99999")
	a.trabajo = &trabajo{}
	m.Avance = a.progreso
	if r := a.conPermiso(context.Background(), m, "instalar"); !r.Bien {
		t.Fatal(r)
	}
	if b, _ := os.ReadFile(f); string(b) != "hola" || <-sale != 0 {
		t.Fatal("no instalado")
	}
	if r := a.conPermiso(context.Background(), m, "restaurar"); !r.Bien {
		t.Fatal(r)
	}
	if b, _ := os.ReadFile(f); string(b) != "konnichiwa" {
		t.Fatal("no restaurado")
	}
	<-sale
	// El ayudante no escribe fuera de la carpeta de un juego.
	m.Data = filepath.Dir(m.Data)
	elevar = func(u string) error {
		if ayudante(u) != 2 {
			t.Error("acepta otra carpeta")
		}
		return os.ErrPermission
	}
	if r := a.conPermiso(context.Background(), m, "restaurar"); r.Bien || !r.Admin {
		t.Fatal(r)
	}
	if ayudante("http://example.org/encargo") != 2 {
		t.Fatal("acepta otro servidor")
	}
}

func TestDescargas(t *testing.T) {
	a, f, cuerpo := prueba(t)
	bueno := *cuerpo
	for _, malo := range [][]byte{{}, bueno[:5], append(append([]byte{}, bueno...), 1), make([]byte, len(bueno))} {
		*cuerpo = malo
		if r := a.trabajar("PCSG99999", "instalar", false); r.Bien || !strings.Contains(r.Texto, "descargado bien") {
			t.Fatal(r)
		}
	}
	if b, _ := os.ReadFile(f); string(b) != "konnichiwa" {
		t.Fatal("tocado")
	}
	*cuerpo = bueno
	if r := a.trabajar("PCSG99999", "instalar", false); !r.Bien {
		t.Fatal(r)
	}
	a.trabajar("PCSG99999", "restaurar", false)
	*cuerpo = nil // sin conexión: usa el que ya guardó
	if r := a.trabajar("PCSG99999", "instalar", false); !r.Bien {
		t.Fatal(r)
	}
}

func TestPermiso(t *testing.T) {
	r := contar(fs.ErrPermission)
	if r.Bien || r.Admin != puedeElevar {
		t.Fatal(r)
	}
}
