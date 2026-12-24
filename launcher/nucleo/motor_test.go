package nucleo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash/adler32"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func num(v int) []byte {
	b := []byte{byte(v & 127)}
	for v >>= 7; v > 0; v >>= 7 {
		b = append([]byte{byte(v&127) | 128}, b...)
	}
	return b
}

// parche de juguete: copia el original entero y le añade cola.
func delta(o, cola []byte) []byte {
	ins := append([]byte{19}, num(len(o))...) // COPY modo 0
	ins = append(append(ins, 1), num(len(cola))...)
	dir := num(0)
	dst := append(append([]byte{}, o...), cola...)
	a := adler32.Checksum(dst)
	c := append(num(len(dst)), 0)
	c = append(c, num(len(cola))...)
	c = append(c, num(len(ins))...)
	c = append(c, num(len(dir))...)
	c = append(c, byte(a>>24), byte(a>>16), byte(a>>8), byte(a))
	c = append(append(append(c, cola...), ins...), dir...)
	p := []byte{0xD6, 0xC3, 0xC4, 0, 0, 5}
	p = append(append(p, num(len(o))...), num(0)...)
	return append(append(p, num(len(c))...), c...)
}

func hu(b []byte) Huella {
	s := sha256.Sum256(b)
	return Huella{int64(len(b)), hex.EncodeToString(s[:])}
}

type mundo struct {
	t      *testing.T
	m      *Motor
	jp, es map[string][]byte
	par    string
}

func monta(t *testing.T, id string, nombres ...string) *mundo {
	w := &mundo{t: t, jp: map[string][]byte{}, es: map[string][]byte{}, par: t.TempDir()}
	data := filepath.Join(t.TempDir(), "Mi Vita ñ [1] & 100%", "ux0", "app", id, "data")
	os.MkdirAll(data, 0o755)
	j := &Juego{Numero: 5, Plataforma: "vita3k", ID: id, Nombre: "Mentira"}
	r := rand.New(rand.NewSource(int64(len(nombres))))
	for i, n := range nombres {
		o := make([]byte, 300000+i*1000)
		r.Read(o)
		cola := []byte("castellano " + n)
		x := delta(o, cola)
		w.jp[n], w.es[n] = o, append(append([]byte{}, o...), cola...)
		os.WriteFile(filepath.Join(data, n), o, 0o644)
		os.WriteFile(filepath.Join(w.par, n+".xdelta"), x, 0o644)
		j.Archivos = append(j.Archivos, Archivo{Nombre: n, Original: hu(o), Resultado: hu(w.es[n]), Parche: Parche{Huella: hu(x), Nombre: n + ".xdelta", URL: Origen + "v/" + n + ".xdelta"}})
	}
	w.m = &Motor{Juego: j, Data: data, EmuladorAbierto: func() bool { return false },
		Parche: func(_ context.Context, p Parche, _ func(int64)) (string, error) {
			return filepath.Join(w.par, p.Nombre), nil
		}}
	return w
}

func (w *mundo) f(n string) string { return filepath.Join(w.m.Data, n) }
func (w *mundo) es_(q map[string][]byte, donde string) {
	w.t.Helper()
	for n, b := range q {
		if g, err := os.ReadFile(w.f(n)); err != nil || !bytes.Equal(g, b) {
			w.t.Fatalf("%s: %s no es lo esperado (%v)", donde, n, err)
		}
	}
	l, _ := os.ReadDir(w.m.Data)
	for _, x := range l {
		if strings.Contains(x.Name(), extParcial) {
			w.t.Fatalf("%s: queda %s", donde, x.Name())
		}
	}
}
func (w *mundo) estado(e Estado) {
	w.t.Helper()
	if g, _ := w.m.Mirar(); g != e {
		w.t.Fatalf("estado %s, esperaba %s", g, e)
	}
}
func (w *mundo) bien(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}
func (w *mundo) mal(err error, texto string) {
	w.t.Helper()
	if err == nil || !strings.Contains(Explicar(err), texto) {
		w.t.Fatalf("esperaba «%s», salió %v", texto, err)
	}
}

var bg = context.Background()
var tres = []string{"GAME.cpk", "STORY.cpk", "SYSTEM.cpk"}

func TestIdaYVuelta(t *testing.T) {
	for _, l := range [][]string{{"GAME.cpk"}, {"STORY.cpk", "SYSTEM.cpk"}, tres} {
		w := monta(t, "PCSG00826", l...)
		w.estado(Japones)
		ult := -1
		w.m.Avance = func(_ string, p int) {
			if p < ult {
				t.Fatalf("el progreso retrocede de %d a %d", ult, p)
			}
			ult = p
		}
		w.bien(w.m.Instalar(bg))
		w.es_(w.es, "instalar")
		w.estado(Castellano)
		if ult != 100 {
			t.Fatal("no llega a 100")
		}
		ult = -1
		w.bien(w.m.Instalar(bg)) // repetir no hace nada
		ult = -1
		w.bien(w.m.Restaurar(bg))
		w.es_(w.jp, "volver")
		w.estado(Japones)
		if d, _ := os.ReadDir(w.m.Data); len(d) != len(l) {
			t.Fatal("sobran archivos")
		}
	}
}

func TestAMedias(t *testing.T) {
	w := monta(t, "PCSG00910", "STORY.cpk", "SYSTEM.cpk")
	w.bien(w.m.Instalar(bg))
	os.Remove(w.f("STORY.cpk"))
	os.Rename(w.f("STORY.cpk.japones"), w.f("STORY.cpk"))
	w.estado(AMedias)
	w.bien(w.m.Instalar(bg))
	w.es_(w.es, "terminar")
	// corte justo entre los dos cambios de nombre
	os.Rename(w.f("STORY.cpk"), w.f("STORY.cpk.parcial"))
	w.bien(w.m.Instalar(bg))
	w.es_(w.es, "tras el corte")
	os.Remove(w.f("SYSTEM.cpk"))
	os.Rename(w.f("SYSTEM.cpk.japones"), w.f("SYSTEM.cpk"))
	w.bien(w.m.Restaurar(bg))
	w.es_(w.jp, "volver a medias")
}

func TestTodoONada(t *testing.T) {
	w := monta(t, "PCSG00826", tres...)
	w.m.Juego.Archivos[2].Resultado.SHA256 = strings.Repeat("0", 64)
	w.mal(w.m.Instalar(bg), "no coincide")
	w.es_(w.jp, "resultado malo en el tercero")
	w = monta(t, "PCSG00826", tres...)
	x := filepath.Join(w.par, "STORY.cpk.xdelta")
	b, _ := os.ReadFile(x)
	os.WriteFile(x, b[:len(b)/2], 0o644)
	w.mal(w.m.Instalar(bg), "no coincide")
	w.es_(w.jp, "parche cortado")
	w = monta(t, "PCSG00826", tres...)
	c, para := context.WithCancel(bg)
	w.m.Avance = func(p string, n int) {
		if strings.HasPrefix(p, "Creando") && n > 60 {
			para()
		}
	}
	w.mal(w.m.Instalar(c), "Cancelado")
	w.es_(w.jp, "cancelar")
	w = monta(t, "PCSG00826", tres...)
	w.m.Parche = func(context.Context, Parche, func(int64)) (string, error) { return "", Aviso{"sin internet"} }
	w.mal(w.m.Instalar(bg), "sin internet")
	w.es_(w.jp, "sin red")
}

func TestCambioFallido(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("solo Windows bloquea archivos abiertos")
	}
	w := monta(t, "PCSG00826", tres...)
	var g *os.File
	w.m.Avance = func(p string, n int) {
		if g == nil && strings.HasPrefix(p, "Creando") {
			g, _ = os.Open(w.f("SYSTEM.cpk"))
		}
	}
	err := w.m.Instalar(bg)
	if g != nil {
		g.Close()
	}
	w.mal(err, "Otro programa")
	w.es_(w.jp, "deshacer")
}

func TestOriginales(t *testing.T) {
	// otro parche, con el original guardado con otro nombre
	w := monta(t, "PCSG00272", "GAME.cpk")
	os.Rename(w.f("GAME.cpk"), w.f("GAME - copia.cpk"))
	os.WriteFile(w.f("GAME.cpk"), []byte("parche inglés"), 0o644)
	w.estado(Desconocido)
	w.bien(w.m.Instalar(bg))
	w.es_(w.es, "desde otro parche")
	if b, _ := os.ReadFile(w.f("GAME.cpk.anterior")); string(b) != "parche inglés" {
		t.Fatal("no se conserva el otro parche")
	}
	// sin original
	w = monta(t, "PCSG00272", "GAME.cpk")
	os.WriteFile(w.f("GAME.cpk"), []byte("x"), 0o644)
	w.mal(w.m.Instalar(bg), "no es el japonés original")
	w.mal(w.m.Restaurar(bg), "No encuentro")
	// elegido a mano
	e := filepath.Join(t.TempDir(), "bueno.bin")
	os.WriteFile(e, w.jp["GAME.cpk"], 0o444)
	w.m.Elegidos = []string{e}
	w.bien(w.m.Instalar(bg))
	w.es_(w.es, "elegido")
	// elegido con el tamaño bueno y el contenido malo
	w = monta(t, "PCSG00272", "GAME.cpk")
	os.WriteFile(w.f("GAME.cpk"), []byte("x"), 0o644)
	os.WriteFile(e+"2", make([]byte, len(w.jp["GAME.cpk"])), 0o644)
	w.m.Elegidos = []string{e + "2"}
	w.mal(w.m.Instalar(bg), "no es el GAME.cpk japonés")
	// copia dañada
	w = monta(t, "PCSG00272", "GAME.cpk")
	w.bien(w.m.Instalar(bg))
	os.WriteFile(w.f("GAME.cpk.japones"), make([]byte, len(w.jp["GAME.cpk"])), 0o644)
	w.mal(w.m.Restaurar(bg), "dañado")
	w.es_(w.es, "copia dañada")
	// original dañado del mismo tamaño
	w = monta(t, "PCSG00272", "GAME.cpk")
	b := bytes.Clone(w.jp["GAME.cpk"])
	b[1000]++
	os.WriteFile(w.f("GAME.cpk"), b, 0o644)
	w.mal(w.m.Instalar(bg), "no es el japonés original")
}

func TestActualizar(t *testing.T) {
	w := monta(t, "PCSG00272", "GAME.cpk")
	w.bien(w.m.Instalar(bg))
	a := &w.m.Juego.Archivos[0]
	a.Anteriores = []Huella{a.Resultado}
	n := []byte("castellano nuevo!!!!!")[:len("castellano GAME.cpk")] // mide igual que la versión anterior
	x := delta(w.jp["GAME.cpk"], n)
	os.WriteFile(filepath.Join(w.par, "GAME.cpk.xdelta"), x, 0o644)
	w.es["GAME.cpk"] = append(bytes.Clone(w.jp["GAME.cpk"]), n...)
	a.Resultado, a.Parche.Huella = hu(w.es["GAME.cpk"]), hu(x)
	w.estado(Anterior)
	w.bien(w.m.Instalar(bg))
	w.es_(w.es, "actualizar")
	w.estado(Castellano)
	if d, _ := os.ReadDir(w.m.Data); len(d) != 2 {
		t.Fatal("la versión anterior del parche no se ha borrado")
	}
}

func TestEntorno(t *testing.T) {
	w := monta(t, "PCSG00272", "GAME.cpk")
	w.m.EmuladorAbierto = func() bool { return true }
	w.mal(w.m.Instalar(bg), "Vita3K está abierto")
	w.m.EmuladorAbierto = func() bool { return false }
	w.m.Libre = func(string) int64 { return 1000 }
	w.mal(w.m.Instalar(bg), "Falta espacio")
	w.es_(w.jp, "sin espacio")
	if Libre(w.m.Data) <= 0 {
		t.Fatal("no se lee el espacio libre")
	}
	if runtime.GOOS != "windows" && os.Getuid() != 0 {
		os.Chmod(w.m.Data, 0o555)
		err := w.m.Instalar(bg)
		os.Chmod(w.m.Data, 0o755)
		if !errors.Is(err, fs.ErrPermission) {
			t.Fatal(err)
		}
	}
	w.m.Juego.Archivos = nil
	w.estado(SinParche)
	w.mal(w.m.Instalar(bg), "todavía no tiene parche")
}

func TestBuscar(t *testing.T) {
	w := monta(t, "PCSG00826", tres...)
	c := &Catalogo{Juegos: []Juego{*w.m.Juego, {ID: "PCSG00272"}}}
	raiz := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(w.m.Data))))
	otra := t.TempDir()
	os.WriteFile(filepath.Join(otra, "config.yml"), []byte("log: 1\r\npref-path: "+raiz+"\r\n"), 0o644)
	for _, d := range []string{raiz, filepath.Join(raiz, "ux0"), filepath.Join(raiz, "ux0", "app"), filepath.Dir(w.m.Data), w.m.Data, otra} {
		r := c.DesdeCarpeta(d)
		if len(r) != 1 || r["PCSG00826"] != w.m.Data {
			t.Fatalf("%s -> %v", d, r)
		}
	}
	if len(c.DesdeCarpeta(t.TempDir())) != 0 {
		t.Fatal("encuentra donde no hay")
	}
	c.Buscar(time.Second, func(string, string) {})
}

func TestCatalogo(t *testing.T) {
	b, err := os.ReadFile("../web/catalogo.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := LeerCatalogo(b)
	if err != nil || len(c.Juegos) != 6 {
		t.Fatal(err)
	}
	s := string(b)
	for _, q := range [][2]string{{"GAME.cpk\"", "../GAME.cpk\""}, {Origen, "https://example.org/"}, {"PCSG00272", "..\\\\PCSG"}, {`"formato": 1`, `"formato": 2`}, {"5b1158fd", "5B1158FD"}} {
		if n := strings.Replace(s, q[0], q[1], 1); n == s {
			t.Fatal("no se ha cambiado nada: " + q[0])
		} else if _, err := LeerCatalogo([]byte(n)); err == nil {
			t.Fatal("acepta " + q[1])
		}
	}
	n := strings.Replace(s, `"numero": 2,`, `"numero": 7, "plataforma": "switch", "id": "X", "nombre": "Y"}, {"numero": 2,`, 1)
	if c, err := LeerCatalogo([]byte(n)); err != nil || len(c.Juegos) != 6 {
		t.Fatal("una plataforma futura no debe estropear el catálogo", err)
	}
}
