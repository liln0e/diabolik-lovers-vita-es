package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"dlcastellano/nucleo"
)

type vistaJuego struct {
	ID         string        `json:"id"`
	Numero     int           `json:"numero"`
	Nombre     string        `json:"nombre"`
	Subtitulo  string        `json:"subtitulo"`
	Version    string        `json:"version"`
	Estado     nucleo.Estado `json:"estado"`
	Originales bool          `json:"originales"`
	Ruta       string        `json:"ruta"`
	Rutas      []string      `json:"rutas"`
}

type trabajo struct {
	ID     string `json:"id"`
	Accion string `json:"accion"`
	Paso   string `json:"paso"`
	Pct    int    `json:"pct"`
}

type resultado struct {
	Bien  bool   `json:"bien"`
	Texto string `json:"texto,omitempty"`
	Admin bool   `json:"admin,omitempty"` // se puede repetir con permiso de administrador
}

type vista struct {
	Modo     string       `json:"modo"`
	Sistema  string       `json:"sistema"`
	Buscando bool         `json:"buscando"`
	Juegos   []vistaJuego `json:"juegos"`
	Trabajo  *trabajo     `json:"trabajo"`
}

type app struct {
	sync.Mutex
	cat      *nucleo.Catalogo
	pagina   fs.FS
	rutas    map[string][]string // la primera es la elegida
	elegidos map[string][]string
	buscando bool
	trabajo  *trabajo
	para     context.CancelFunc
	encargos map[string]*encargo
	oyentes  map[chan struct{}]bool
	alguien  time.Time // última vez que hubo una página abierta
	clave    string
	host     string
}

func nuevaApp(c *nucleo.Catalogo, pagina fs.FS) *app {
	return &app{cat: c, pagina: pagina, rutas: map[string][]string{}, elegidos: map[string][]string{}, buscando: true,
		encargos: map[string]*encargo{}, oyentes: map[chan struct{}]bool{}, alguien: time.Now(), clave: rand.Text()}
}

func (a *app) avisar() {
	a.Lock()
	defer a.Unlock()
	for c := range a.oyentes {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

func (a *app) vista() vista {
	a.Lock()
	v := vista{Modo: "app", Sistema: runtime.GOOS, Buscando: a.buscando}
	if a.trabajo != nil {
		t := *a.trabajo
		v.Trabajo = &t
	}
	cat := a.cat
	rutas := map[string][]string{}
	for k, l := range a.rutas {
		rutas[k] = append([]string{}, l...)
	}
	a.Unlock()
	for i := range cat.Juegos {
		j := &cat.Juegos[i]
		w := vistaJuego{ID: j.ID, Numero: j.Numero, Nombre: j.Nombre, Subtitulo: j.Subtitulo, Version: j.Version, Estado: nucleo.Falta, Rutas: append([]string{}, rutas[j.ID]...)}
		if len(j.Archivos) == 0 {
			w.Estado = nucleo.SinParche
		} else if len(w.Rutas) > 0 {
			w.Estado, w.Originales = (&nucleo.Motor{Juego: j, Data: w.Rutas[0]}).Mirar()
		}
		if len(w.Rutas) > 0 {
			w.Ruta = w.Rutas[0]
		}
		v.Juegos = append(v.Juegos, w)
	}
	return v
}

func (a *app) anadir(id, data string, primera bool) {
	a.Lock()
	l := []string{}
	for _, x := range a.rutas[id] {
		if x != data {
			l = append(l, x)
		} else if !primera {
			a.Unlock()
			return
		}
	}
	if primera {
		l = append([]string{data}, l...)
	} else {
		l = append(l, data)
	}
	a.rutas[id] = l
	a.Unlock()
	a.avisar()
}

// preparar busca los juegos y mira si hay un catálogo más nuevo.
func (a *app) preparar() {
	var g sync.WaitGroup
	g.Go(func() {
		if c, err := catalogoNuevo(); err == nil {
			a.Lock()
			if a.trabajo == nil {
				a.cat = c
			}
			a.Unlock()
			a.avisar()
		}
	})
	a.Lock()
	c := a.cat
	a.Unlock()
	c.Buscar(20*time.Second, func(id, data string) { a.anadir(id, data, false) })
	g.Wait()
	a.Lock()
	a.buscando = false
	a.Unlock()
	a.avisar()
}

func (a *app) motor(id string) (*nucleo.Motor, error) {
	a.Lock()
	defer a.Unlock()
	j := a.cat.Juego(id)
	if j == nil || len(a.rutas[id]) == 0 {
		return nil, nucleo.Aviso{Texto: "Primero dime dónde está el juego."}
	}
	return &nucleo.Motor{Juego: j, Data: a.rutas[id][0], Elegidos: a.elegidos[id], Parche: parche}, nil
}

func (a *app) progreso(paso string, pct int) {
	a.Lock()
	cambia := a.trabajo != nil && (a.trabajo.Paso != paso || a.trabajo.Pct != pct)
	if cambia {
		a.trabajo.Paso, a.trabajo.Pct = paso, pct
	}
	a.Unlock()
	if cambia {
		a.avisar()
	}
}

func hacer(ctx context.Context, m *nucleo.Motor, accion string) error {
	if accion == "restaurar" {
		return m.Restaurar(ctx)
	}
	return m.Instalar(ctx)
}

func (a *app) trabajar(id, accion string, admin bool) resultado {
	m, err := a.motor(id)
	if err != nil {
		return resultado{Texto: nucleo.Explicar(err)}
	}
	ctx, para := context.WithCancel(context.Background())
	defer para()
	a.Lock()
	if a.trabajo != nil {
		a.Unlock()
		return resultado{Texto: "Ya hay un trabajo en marcha."}
	}
	a.trabajo, a.para = &trabajo{ID: id, Accion: accion, Paso: "Preparando"}, para
	a.Unlock()
	a.avisar()
	defer func() {
		a.Lock()
		a.trabajo, a.para = nil, nil
		a.Unlock()
		a.avisar()
	}()
	m.Avance = a.progreso
	if admin && puedeElevar {
		return a.conPermiso(ctx, m, accion)
	}
	err = hacer(ctx, m, accion)
	return contar(err)
}

func contar(err error) resultado {
	if err == nil {
		return resultado{Bien: true}
	}
	r := resultado{Texto: nucleo.Explicar(err)}
	if errors.Is(err, fs.ErrPermission) {
		if puedeElevar {
			r.Admin = true
			r.Texto = "Esa carpeta está protegida por Windows. Puedo seguir si me das permiso de administrador."
		} else {
			r.Texto = "Tu usuario no puede escribir en la carpeta del juego. Cambia los permisos de esa carpeta o mueve el juego a una tuya, y prueba otra vez."
		}
	}
	return r
}

// ---- página -----------------------------------------------------------------

func (a *app) servir() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	a.host = l.Addr().String()
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", a.archivo("index.html"))
	m.HandleFunc("GET /estilo.css", a.archivo("estilo.css"))
	m.HandleFunc("GET /interfaz.js", a.archivo("interfaz.js"))
	m.HandleFunc("GET /motor.js", a.archivo("motor-app.js"))
	m.HandleFunc("GET /licencias.txt", a.archivo("licencias.txt"))
	m.HandleFunc("GET /eventos", a.eventos)
	m.HandleFunc("POST /hacer", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if ac := q.Get("accion"); ac == "instalar" || ac == "restaurar" {
			responder(w, a.trabajar(q.Get("id"), ac, q.Get("admin") == "1"))
		}
	})
	m.HandleFunc("POST /cancelar", func(w http.ResponseWriter, _ *http.Request) {
		a.Lock()
		if a.para != nil {
			a.para()
		}
		a.Unlock()
		responder(w, resultado{Bien: true})
	})
	m.HandleFunc("POST /listar", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.listar(r.URL.Query().Get("dir"), r.URL.Query().Get("id")))
	})
	m.HandleFunc("POST /carpeta", func(w http.ResponseWriter, r *http.Request) { responder(w, a.carpeta(r.URL.Query().Get("dir"))) })
	m.HandleFunc("POST /original", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.original(r.URL.Query().Get("id"), r.URL.Query().Get("dir")))
	})
	m.HandleFunc("POST /encargo", a.darEncargo)
	m.HandleFunc("POST /encargo/avance", a.avanceEncargo)
	base := "/" + a.clave
	todo := http.StripPrefix(base, m)
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ninguna otra web puede hablar con el launcher: hace falta la clave,
		// la dirección exacta y, para actuar, una cabecera propia.
		if r.Host != a.host || !strings.HasPrefix(r.URL.Path, base+"/") || r.Method != "GET" && r.Header.Get("X-DL") != "1" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		todo.ServeHTTP(w, r)
	}))
	return "http://" + a.host + base + "/", nil
}

func responder(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (a *app) archivo(n string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := fs.ReadFile(a.pagina, n)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		tipos := map[string]string{".html": "text/html", ".css": "text/css", ".js": "text/javascript", ".txt": "text/plain"}
		w.Header().Set("Content-Type", tipos[filepath.Ext(n)]+"; charset=utf-8")
		w.Write(b)
	}
}

func (a *app) eventos(w http.ResponseWriter, r *http.Request) {
	c := make(chan struct{}, 1)
	c <- struct{}{}
	a.Lock()
	a.oyentes[c] = true
	a.Unlock()
	defer func() {
		a.Lock()
		delete(a.oyentes, c)
		a.alguien = time.Now()
		a.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	f := w.(http.Flusher)
	for {
		select {
		case <-r.Context().Done():
			return
		case <-c:
		case <-time.After(15 * time.Second):
		}
		b, _ := json.Marshal(a.vista())
		if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
			return
		}
		f.Flush()
	}
}

// esperar termina el programa cuando ya no queda ninguna página abierta.
func (a *app) esperar(primera time.Duration) {
	limite := primera
	for {
		time.Sleep(time.Second)
		a.Lock()
		if len(a.oyentes) > 0 {
			limite = 8 * time.Second
			a.alguien = time.Now()
		}
		fin := a.trabajo == nil && time.Since(a.alguien) > limite
		a.Unlock()
		if fin {
			return
		}
	}
}

// ---- elegir carpeta u original ----------------------------------------------

type lista struct {
	Dir      string   `json:"dir"`
	Padre    string   `json:"padre"`
	Carpetas []string `json:"carpetas"`
	Archivos []string `json:"archivos"` // originales posibles, al elegir uno
	Sitios   []string `json:"sitios"`
	Texto    string   `json:"texto,omitempty"`
}

func (a *app) listar(dir, id string) lista {
	casa, _ := os.UserHomeDir()
	if dir == "" {
		dir = casa
	}
	l := lista{Dir: filepath.Clean(dir), Sitios: append([]string{casa}, nucleo.Unidades()...)}
	if p := filepath.Dir(l.Dir); p != l.Dir {
		l.Padre = p
	}
	d, err := os.ReadDir(l.Dir)
	if err != nil {
		l.Texto = "No puedo abrir esa carpeta."
	}
	a.Lock()
	j := a.cat.Juego(id)
	a.Unlock()
	for _, x := range d {
		f := filepath.Join(l.Dir, x.Name())
		i, err := os.Stat(f)
		if err != nil {
			continue
		}
		if i.IsDir() {
			if !strings.HasPrefix(x.Name(), "$") {
				l.Carpetas = append(l.Carpetas, x.Name())
			}
		} else if j != nil {
			for _, y := range j.Archivos {
				if i.Size() == y.Original.Bytes {
					l.Archivos = append(l.Archivos, x.Name())
					break
				}
			}
		}
	}
	sort.Slice(l.Carpetas, func(i, k int) bool { return strings.ToLower(l.Carpetas[i]) < strings.ToLower(l.Carpetas[k]) })
	return l
}

func (a *app) carpeta(dir string) resultado {
	a.Lock()
	c := a.cat
	a.Unlock()
	r := c.DesdeCarpeta(dir)
	if len(r) == 0 {
		return resultado{Texto: "Ahí no hay ningún juego de la saga. Elige la carpeta de datos de Vita3K, la que tiene dentro «ux0»."}
	}
	for id, d := range r {
		a.anadir(id, d, true)
	}
	return resultado{Bien: true}
}

func (a *app) original(id, f string) resultado {
	a.Lock()
	a.elegidos[id] = append([]string{f}, a.elegidos[id]...)
	a.Unlock()
	return a.trabajar(id, "instalar", false)
}
