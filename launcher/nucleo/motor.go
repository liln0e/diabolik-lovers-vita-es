package nucleo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"dlcastellano/vcdiff"
)

// Aviso es un error con un texto pensado para quien usa el programa.
type Aviso struct{ Texto string }

func (a Aviso) Error() string { return a.Texto }

func aviso(f string, v ...any) error { return Aviso{fmt.Sprintf(f, v...)} }

type Estado string

const (
	Falta       Estado = "falta"       // no están los archivos del juego
	Japones     Estado = "japones"     // original
	Castellano  Estado = "castellano"  // parche puesto
	Anterior    Estado = "anterior"    // versión anterior del parche
	AMedias     Estado = "a-medias"    // unos archivos sí y otros no
	Desconocido Estado = "desconocido" // otro parche o archivo dañado
	SinParche   Estado = "sin-parche"  // aún no hay traducción de este juego
)

const (
	extOriginal = ".japones"  // el original, guardado al lado
	extParcial  = ".parcial"  // solo existe mientras se instala
	extOtro     = ".anterior" // otro parche que hubiera antes
)

// Motor trabaja sobre una carpeta «data» de un juego.
type Motor struct {
	Juego           *Juego
	Data            string
	Elegidos        []string // originales elegidos a mano
	Avance          func(paso string, pct int)
	Parche          func(ctx context.Context, p Parche, avance func(int64)) (string, error)
	EmuladorAbierto func() bool
	Libre           func(dir string) int64
}

func tam(f string) int64 {
	i, err := os.Stat(f)
	if err != nil || i.IsDir() {
		return -1
	}
	return i.Size()
}

func (m *Motor) ruta(a *Archivo) string { return filepath.Join(m.Data, a.Nombre) }

func (m *Motor) avance(paso string, pct float64) {
	if m.Avance != nil {
		m.Avance(paso, max(0, min(100, int(pct))))
	}
}

// ---- estado -----------------------------------------------------------------

func (a *Archivo) porSHA(sha string) Estado {
	switch sha {
	case a.Original.SHA256:
		return Japones
	case a.Resultado.SHA256:
		return Castellano
	}
	for _, h := range a.Anteriores {
		if h.SHA256 == sha {
			return Anterior
		}
	}
	return Desconocido
}

// Vistazo rápido por tamaño. Solo calcula la huella si dos versiones miden igual.
func (m *Motor) mirar(a *Archivo) Estado {
	t := tam(m.ruta(a))
	if t < 0 {
		return Falta
	}
	hay := map[Estado]bool{}
	if t == a.Original.Bytes {
		hay[Japones] = true
	}
	if t == a.Resultado.Bytes {
		hay[Castellano] = true
	}
	for _, h := range a.Anteriores {
		if t == h.Bytes {
			hay[Anterior] = true
		}
	}
	if len(hay) == 0 {
		return Desconocido
	}
	if len(hay) == 1 {
		for e := range hay {
			return e
		}
	}
	sha, err := shaGuardado(m.ruta(a))
	if err != nil {
		return Desconocido
	}
	return a.porSHA(sha)
}

func juntar(l []Estado) Estado {
	n := map[Estado]int{}
	for _, e := range l {
		n[e]++
	}
	switch {
	case len(l) == 0:
		return SinParche
	case n[Desconocido] > 0:
		return Desconocido
	case n[Falta] > 0:
		return Falta
	case n[Japones] == len(l):
		return Japones
	case n[Castellano] == len(l):
		return Castellano
	case n[Anterior] > 0 && n[Japones] == 0:
		return Anterior
	}
	return AMedias
}

// Mirar dice cómo está el juego y si se podría volver al japonés.
func (m *Motor) Mirar() (e Estado, originales bool) {
	var l []Estado
	originales = len(m.Juego.Archivos) > 0
	for i := range m.Juego.Archivos {
		a := &m.Juego.Archivos[i]
		s := m.mirar(a)
		l = append(l, s)
		if s != Japones && len(m.candidatos(a)) == 0 {
			originales = false
		}
	}
	return juntar(l), originales
}

var (
	memSHA   = map[string]string{}
	memCerro sync.Mutex
)

func shaGuardado(f string) (string, error) {
	i, err := os.Stat(f)
	if err != nil {
		return "", err
	}
	k := fmt.Sprint(f, "|", i.Size(), "|", i.ModTime().UnixNano())
	memCerro.Lock()
	defer memCerro.Unlock()
	if s, ok := memSHA[k]; ok {
		return s, nil
	}
	s, err := sha(context.Background(), f, nil)
	if err == nil {
		memSHA[k] = s
	}
	return s, err
}

func sha(ctx context.Context, f string, avance func(int64)) (string, error) {
	r, err := os.Open(f)
	if err != nil {
		return "", err
	}
	defer r.Close()
	h, b := sha256.New(), make([]byte, 4<<20)
	var hecho int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := r.Read(b)
		h.Write(b[:n])
		hecho += int64(n)
		if avance != nil {
			avance(hecho)
		}
		if err == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

// ---- originales guardados ---------------------------------------------------

// candidatos: archivos con el tamaño del original, tengan el nombre que tengan
// (GAME.cpk_bak, «GAME - copia.cpk»…), en data y en la carpeta del juego.
func (m *Motor) candidatos(a *Archivo) []string {
	var l []string
	mia := m.ruta(a) + extOriginal
	if tam(mia) == a.Original.Bytes {
		l = append(l, mia)
	}
	usados := map[string]bool{strings.ToLower(filepath.Base(mia)): true}
	for i := range m.Juego.Archivos {
		usados[strings.ToLower(m.Juego.Archivos[i].Nombre)] = true
	}
	for _, c := range []string{m.Data, filepath.Dir(m.Data)} {
		d, _ := os.ReadDir(c)
		for _, x := range d {
			n := strings.ToLower(x.Name())
			if x.IsDir() || usados[n] || strings.HasSuffix(n, extParcial) {
				continue
			}
			if f := filepath.Join(c, x.Name()); tam(f) == a.Original.Bytes {
				l = append(l, f)
			}
		}
	}
	return l
}

func libre(f string) string {
	if _, err := os.Lstat(f); errors.Is(err, fs.ErrNotExist) {
		return f
	}
	for i := 2; ; i++ {
		if _, err := os.Lstat(f + strconv.Itoa(i)); errors.Is(err, fs.ErrNotExist) {
			return f + strconv.Itoa(i)
		}
	}
}

func borrar(f string) error {
	os.Chmod(f, 0o644)
	err := os.Remove(f)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func apartar(f string) error {
	if tam(f) < 0 {
		return nil
	}
	return os.Rename(f, libre(f+".otro"))
}

// asegurar deja el japonés, comprobado, como X.cpk.japones.
func (m *Motor) asegurar(ctx context.Context, a *Archivo, av func(int64)) (bool, error) {
	mia := m.ruta(a) + extOriginal
	for _, f := range m.candidatos(a) {
		s, err := sha(ctx, f, av)
		if err != nil {
			return false, err
		}
		if s != a.Original.SHA256 {
			continue
		}
		if f != mia {
			if err := apartar(mia); err != nil {
				return false, err
			}
			return true, os.Rename(f, mia)
		}
		return true, nil
	}
	for _, f := range m.Elegidos {
		if tam(f) != a.Original.Bytes {
			continue
		}
		if err := m.espacio(a.Original.Bytes + a.Resultado.Bytes); err != nil {
			return false, err
		}
		tmp := mia + extParcial
		defer borrar(tmp)
		s, err := copiar(ctx, f, tmp, av)
		if err != nil {
			return false, err
		}
		if s != a.Original.SHA256 {
			return false, aviso("El archivo que has elegido no es el %s japonés original de la versión 01.00. No he cambiado nada.", a.Nombre)
		}
		if err := apartar(mia); err != nil {
			return false, err
		}
		return true, os.Rename(tmp, mia)
	}
	return false, nil
}

func copiar(ctx context.Context, de, a string, av func(int64)) (string, error) {
	o, err := os.Open(de)
	if err != nil {
		return "", err
	}
	defer o.Close()
	d, err := os.Create(a)
	if err != nil {
		return "", err
	}
	defer d.Close()
	h, b := sha256.New(), make([]byte, 4<<20)
	var hecho int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := o.Read(b)
		if n > 0 {
			h.Write(b[:n])
			if _, err := d.Write(b[:n]); err != nil {
				return "", err
			}
			hecho += int64(n)
			av(hecho)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	if err := d.Sync(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), d.Close()
}

func (m *Motor) espacio(hace int64) error {
	hace += 64 << 20
	if m.Libre == nil {
		m.Libre = Libre
	}
	if l := m.Libre(m.Data); l >= 0 && l < hace {
		return aviso("Falta espacio en el disco del juego: hacen falta unos %s GB libres.",
			strings.Replace(strconv.FormatFloat(math.Ceil(float64(hace)/1e8)/10, 'f', 1, 64), ".", ",", 1))
	}
	return nil
}

func (m *Motor) reinstalar() string {
	return "Si guardaste el original, elígelo con el botón. Si no, reinstala el juego japonés en Vita3K, pero copia antes tus partidas: están en ux0/user/00/savedata/" + m.Juego.ID + "."
}

// ---- instalar y volver ------------------------------------------------------

// preparar comprueba que se puede escribir y arregla un corte anterior.
func (m *Motor) preparar() error {
	abierto := m.EmuladorAbierto
	if abierto == nil {
		abierto = EmuladorAbierto
	}
	if abierto() {
		return aviso("Vita3K está abierto. Ciérralo del todo y vuelve a pulsar el botón.")
	}
	p := filepath.Join(m.Data, ".dl-prueba"+extParcial)
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	f.Close()
	if err := borrar(p); err != nil {
		return err
	}
	for i := range m.Juego.Archivos {
		f := m.ruta(&m.Juego.Archivos[i])
		if tam(f) < 0 && tam(f+extOriginal) >= 0 {
			if err := os.Rename(f+extOriginal, f); err != nil {
				return err
			}
		}
		for _, x := range []string{f + extParcial, f + extOriginal + extParcial} {
			if err := borrar(x); err != nil {
				return err
			}
		}
		if tam(f) >= 0 {
			if err := Ocupado(f); err != nil {
				return err
			}
		}
	}
	return nil
}

// Cambio de nombres que se puede deshacer si falla uno de los pasos.
type cambios [][2]string

func (c *cambios) mover(de, a string) error {
	if err := os.Rename(de, a); err != nil {
		return err
	}
	*c = append(*c, [2]string{de, a})
	memCerro.Lock()
	clear(memSHA) // dos versiones pueden coincidir en tamaño y hora
	memCerro.Unlock()
	return nil
}

func (c cambios) deshacer() {
	for i := len(c) - 1; i >= 0; i-- {
		os.Rename(c[i][1], c[i][0])
	}
}

// Instalar pone el parche. O cambian todos los archivos del juego o ninguno.
func (m *Motor) Instalar(ctx context.Context) error {
	if len(m.Juego.Archivos) == 0 {
		return aviso("Este juego todavía no tiene parche.")
	}
	if err := m.preparar(); err != nil {
		return err
	}
	type obra struct {
		a      *Archivo
		e      Estado
		parche string
		fuente string
	}
	var obras []*obra
	var total, hecho, hace, baja int64
	for i := range m.Juego.Archivos {
		a := &m.Juego.Archivos[i]
		total += a.Original.Bytes*2 + a.Resultado.Bytes
	}
	pct := func(n int64) float64 { return 5 + 93*float64(hecho+n)/float64(total) }

	for i := range m.Juego.Archivos {
		a := &m.Juego.Archivos[i]
		o := &obra{a: a, e: m.mirar(a), fuente: m.ruta(a)}
		if o.e != Falta && o.e != Desconocido {
			s, err := sha(ctx, m.ruta(a), func(n int64) { m.avance("Comprobando tu juego", pct(n)) })
			if err != nil {
				return err
			}
			o.e = a.porSHA(s)
		}
		hecho += a.Original.Bytes
		if o.e == Castellano {
			hecho += a.Original.Bytes + a.Resultado.Bytes
			continue
		}
		if o.e != Japones {
			ok, err := m.asegurar(ctx, a, func(n int64) { m.avance("Comprobando el original guardado", pct(n)) })
			if err != nil {
				return err
			}
			if !ok {
				return aviso("Tu %s no es el japonés original de la versión 01.00: puede llevar otro parche o estar dañado. No he cambiado nada.\n\n%s", a.Nombre, m.reinstalar())
			}
			o.fuente = m.ruta(a) + extOriginal
		}
		hecho += a.Original.Bytes
		hace += a.Resultado.Bytes
		baja += a.Parche.Bytes
		obras = append(obras, o)
	}
	if len(obras) == 0 {
		m.avance("Listo", 100)
		return nil
	}
	if err := m.espacio(hace); err != nil {
		return err
	}
	var bajado int64
	for _, o := range obras {
		var err error
		o.parche, err = m.Parche(ctx, o.a.Parche, func(n int64) {
			m.avance("Descargando el parche", 5*float64(bajado+n)/float64(baja))
		})
		if err != nil {
			return err
		}
		bajado += o.a.Parche.Bytes
	}
	defer func() {
		for _, o := range obras {
			borrar(m.ruta(o.a) + extParcial)
		}
	}()
	for _, o := range obras {
		if err := m.crear(ctx, o.a, o.fuente, o.parche, func(n int64) { m.avance("Creando la versión en castellano", pct(n)) }); err != nil {
			return err
		}
		hecho += o.a.Resultado.Bytes
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Hasta aquí el juego no se ha tocado. Ahora solo se cambian nombres.
	var c cambios
	var sobra []string
	err := func() error {
		for _, o := range obras {
			f := m.ruta(o.a)
			if o.e == Japones {
				if tam(f+extOriginal) >= 0 {
					if err := c.mover(f+extOriginal, libre(f+extOtro)); err != nil {
						return err
					}
				}
				if err := c.mover(f, f+extOriginal); err != nil {
					return err
				}
			} else if tam(f) >= 0 {
				v := libre(f + extOtro)
				if err := c.mover(f, v); err != nil {
					return err
				}
				if o.e == Anterior {
					sobra = append(sobra, v)
				}
			}
			if err := c.mover(f+extParcial, f); err != nil {
				return err
			}
		}
		return nil
	}()
	if err != nil {
		c.deshacer()
		return err
	}
	for _, f := range sobra {
		borrar(f)
	}
	m.avance("Listo", 100)
	return nil
}

func (m *Motor) crear(ctx context.Context, a *Archivo, fuente, parche string, av func(int64)) error {
	o, err := os.Open(fuente)
	if err != nil {
		return err
	}
	defer o.Close()
	x, err := os.Open(parche)
	if err != nil {
		return err
	}
	defer x.Close()
	s, err := os.Create(m.ruta(a) + extParcial)
	if err != nil {
		return err
	}
	defer s.Close()
	h := sha256.New()
	var n int64
	err = vcdiff.Aplicar(o, a.Original.Bytes, x, func(b []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		h.Write(b)
		n += int64(len(b))
		av(n)
		_, err := s.Write(b)
		return err
	})
	if err != nil && !errors.Is(err, vcdiff.Roto) {
		return err
	}
	if err != nil || n != a.Resultado.Bytes || hex.EncodeToString(h.Sum(nil)) != a.Resultado.SHA256 {
		return aviso("El archivo creado no coincide con el esperado, así que lo he descartado. Tu juego sigue como estaba.")
	}
	if err := s.Sync(); err != nil {
		return err
	}
	return s.Close()
}

// Restaurar deja el juego en japonés.
func (m *Motor) Restaurar(ctx context.Context) error {
	if err := m.preparar(); err != nil {
		return err
	}
	var total, hecho int64
	for i := range m.Juego.Archivos {
		total += 2 * m.Juego.Archivos[i].Original.Bytes
	}
	pct := func(n int64) float64 { return 98 * float64(hecho+n) / float64(total) }
	type obra struct {
		a *Archivo
		e Estado
	}
	var obras []obra
	for i := range m.Juego.Archivos {
		a := &m.Juego.Archivos[i]
		e := m.mirar(a)
		if e != Falta && e != Desconocido {
			s, err := sha(ctx, m.ruta(a), func(n int64) { m.avance("Comprobando tu juego", pct(n)) })
			if err != nil {
				return err
			}
			e = a.porSHA(s)
		}
		hecho += a.Original.Bytes
		if e != Japones {
			habia := tam(m.ruta(a)+extOriginal) >= 0
			ok, err := m.asegurar(ctx, a, func(n int64) { m.avance("Comprobando el original guardado", pct(n)) })
			if err != nil {
				return err
			}
			if !ok && habia {
				return aviso("El original guardado está dañado, así que no lo he usado. El juego sigue como estaba.")
			}
			if !ok {
				return aviso("No encuentro el %s original guardado. %s", a.Nombre, m.reinstalar())
			}
			obras = append(obras, obra{a, e})
		}
		hecho += a.Original.Bytes
	}
	var c cambios
	var sobra []string
	for _, o := range obras {
		f := m.ruta(o.a)
		var err error
		if tam(f) >= 0 {
			v := libre(f + extOtro)
			if err = c.mover(f, v); err == nil && (o.e == Castellano || o.e == Anterior) {
				sobra = append(sobra, v)
			}
		}
		if err == nil {
			err = c.mover(f+extOriginal, f)
		}
		if err != nil {
			c.deshacer()
			return err
		}
	}
	for _, f := range sobra {
		borrar(f)
	}
	m.avance("Listo", 100)
	return nil
}

// Explicar convierte un error en un texto claro.
func Explicar(err error) string {
	var a Aviso
	switch {
	case errors.As(err, &a):
		return a.Texto
	case errors.Is(err, context.Canceled):
		return "Cancelado. El juego sigue como estaba."
	case errors.Is(err, fs.ErrPermission):
		return "No tengo permiso para escribir en la carpeta del juego."
	case enUso(err):
		return "Otro programa está usando los archivos del juego. Cierra Vita3K (mira también en la bandeja del sistema) y prueba otra vez."
	case lleno(err):
		return "Se ha llenado el disco. Libera espacio y prueba otra vez."
	}
	return "Ha fallado algo que no esperaba. El juego sigue como estaba."
}
