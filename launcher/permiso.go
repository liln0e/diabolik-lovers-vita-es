package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"dlcastellano/nucleo"
)

// Cuando la carpeta está protegida, el launcher no se reinicia como
// administrador: abre un ayudante que hace solo ese encargo y termina.
type encargo struct {
	Juego    nucleo.Juego `json:"juego"`
	Data     string       `json:"data"`
	Elegidos []string     `json:"elegidos"`
	Parches  []string     `json:"parches"`
	Accion   string       `json:"accion"`
	ctx      context.Context
	avance   func(string, int)
	fin      chan resultado
	visto    chan struct{}
}

type parte struct {
	Paso string     `json:"paso"`
	Pct  int        `json:"pct"`
	Fin  *resultado `json:"fin"`
}

func (a *app) conPermiso(ctx context.Context, m *nucleo.Motor, accion string) resultado {
	e := &encargo{Juego: *m.Juego, Data: m.Data, Elegidos: m.Elegidos, Accion: accion, ctx: ctx, avance: m.Avance, fin: make(chan resultado, 1), visto: make(chan struct{}, 1)}
	if accion == "instalar" { // se descarga sin permisos especiales
		for _, x := range m.Juego.Archivos {
			f, err := parche(ctx, x.Parche, func(n int64) { m.Avance("Descargando el parche", int(5*n/x.Parche.Bytes)) })
			if err != nil {
				return contar(err)
			}
			e.Parches = append(e.Parches, f)
		}
	}
	clave := rand.Text()
	a.Lock()
	a.encargos[clave] = e
	a.Unlock()
	defer func() {
		a.Lock()
		delete(a.encargos, clave)
		a.Unlock()
	}()
	m.Avance("Esperando tu permiso", 5)
	if err := elevar("http://" + a.host + "/" + a.clave + "/encargo?c=" + clave); err != nil {
		return resultado{Texto: "Sin ese permiso no puedo escribir en la carpeta. El juego sigue como estaba.", Admin: true}
	}
	for {
		select {
		case r := <-e.fin:
			return r
		case <-e.visto:
		case <-time.After(2 * time.Minute):
			return resultado{Texto: "El trabajo se ha interrumpido. Pulsa otra vez el botón y lo termino."}
		}
	}
}

func (a *app) encargoDe(r *http.Request) *encargo {
	a.Lock()
	defer a.Unlock()
	return a.encargos[r.URL.Query().Get("c")]
}

func (a *app) darEncargo(w http.ResponseWriter, r *http.Request) {
	if e := a.encargoDe(r); e != nil {
		responder(w, e)
		return
	}
	http.NotFound(w, r)
}

func (a *app) avanceEncargo(w http.ResponseWriter, r *http.Request) {
	e := a.encargoDe(r)
	var p parte
	if e == nil || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&p) != nil {
		http.NotFound(w, r)
		return
	}
	select {
	case e.visto <- struct{}{}:
	default:
	}
	if p.Fin != nil {
		e.fin <- *p.Fin
	} else if p.Paso != "" {
		e.avance(p.Paso, max(5, p.Pct))
	}
	responder(w, e.ctx.Err() != nil) // true: hay que cancelar
}

// ayudante es lo único que se ejecuta con permiso de administrador.
func ayudante(dir string) int {
	u, err := url.Parse(dir)
	if err != nil || u.Hostname() != "127.0.0.1" {
		return 2
	}
	pide := func(ruta string, manda, recibe any) error {
		b, _ := json.Marshal(manda)
		v := *u
		v.Path += ruta
		q, _ := http.NewRequest("POST", v.String(), bytes.NewReader(b))
		q.Header.Set("X-DL", "1")
		c := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{}}
		r, err := c.Do(q)
		if err != nil {
			return err
		}
		defer r.Body.Close()
		return json.NewDecoder(r.Body).Decode(recibe)
	}
	var e encargo
	if pide("", nil, &e) != nil {
		return 2
	}
	// Los datos se validan otra vez: solo se escribe en …\<juego>\data.
	b, _ := json.Marshal(nucleo.Catalogo{Formato: 1, Juegos: []nucleo.Juego{e.Juego}})
	if _, err := nucleo.LeerCatalogo(b); err != nil || !filepath.IsAbs(e.Data) ||
		!strings.EqualFold(filepath.Base(e.Data), "data") || !strings.EqualFold(filepath.Base(filepath.Dir(e.Data)), e.Juego.ID) {
		return 2
	}
	ctx, para := context.WithCancel(context.Background())
	defer para()
	pasos := make(chan parte, 1)
	acaba := make(chan struct{})
	go func() {
		defer close(acaba)
		t := time.NewTicker(500 * time.Millisecond)
		defer t.Stop()
		fallos := 0
		ult := parte{Paso: "Preparando"}
		for {
			select {
			case p, ok := <-pasos:
				if !ok {
					return
				}
				ult = p
				continue
			case <-t.C:
			}
			var cancelar bool
			if err := pide("/avance", ult, &cancelar); err != nil {
				fallos++
			} else {
				fallos = 0
			}
			if cancelar || fallos > 5 {
				para()
			}
		}
	}()
	m := &nucleo.Motor{Juego: &e.Juego, Data: e.Data, Elegidos: e.Elegidos,
		Avance: func(p string, n int) { pasos <- parte{Paso: p, Pct: n} },
		Parche: func(_ context.Context, p nucleo.Parche, _ func(int64)) (string, error) {
			for i, x := range e.Juego.Archivos {
				if x.Parche == p && i < len(e.Parches) && correcto(e.Parches[i], p.Huella) {
					return e.Parches[i], nil
				}
			}
			return "", nucleo.Aviso{Texto: "Falta el archivo del parche. Prueba otra vez."}
		}}
	r := contar(hacer(ctx, m, e.Accion))
	close(pasos)
	<-acaba
	r.Admin = false
	var nada bool
	if pide("/avance", parte{Fin: &r}, &nada) != nil || !r.Bien {
		return 1
	}
	return 0
}
