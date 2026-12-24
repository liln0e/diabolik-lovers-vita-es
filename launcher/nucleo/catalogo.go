// Paquete nucleo instala y quita los parches de los juegos del catálogo.
package nucleo

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

type Huella struct {
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type Parche struct {
	Huella
	Nombre string `json:"nombre"`
	URL    string `json:"url"`
}

type Archivo struct {
	Nombre     string   `json:"nombre"`
	Original   Huella   `json:"original"`
	Resultado  Huella   `json:"resultado"`
	Parche     Parche   `json:"parche"`
	Anteriores []Huella `json:"anteriores,omitempty"`
}

type Juego struct {
	Numero     int       `json:"numero"`
	Plataforma string    `json:"plataforma"`
	ID         string    `json:"id"`
	Nombre     string    `json:"nombre"`
	Subtitulo  string    `json:"subtitulo,omitempty"`
	Version    string    `json:"version,omitempty"`
	Archivos   []Archivo `json:"archivos,omitempty"`
}

type Catalogo struct {
	Formato int     `json:"formato"`
	Juegos  []Juego `json:"juegos"`
}

// Plataformas que sabe manejar este launcher, con la forma de sus identificadores.
// Para otra consola se añade aquí, y en buscar.go dónde guarda su emulador los juegos.
var plataformas = map[string]*regexp.Regexp{
	"vita3k": regexp.MustCompile(`^PCS[A-Z][0-9]{5}$`),
}

// Origen es el único sitio del que se aceptan parches.
var Origen = "https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/"

var (
	reCpk    = regexp.MustCompile(`^[A-Z0-9_]{1,40}\.cpk$`)
	reParche = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}\.xdelta$`)
	reSHA    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func (h Huella) bien() bool { return h.Bytes > 0 && h.Bytes < 1<<33 && reSHA.MatchString(h.SHA256) }

// LeerCatalogo rechaza cualquier dato raro: el catálogo puede venir de internet.
func LeerCatalogo(b []byte) (*Catalogo, error) {
	var c Catalogo
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	mal := errors.New("catálogo no válido")
	if c.Formato != 1 || len(c.Juegos) == 0 {
		return nil, mal
	}
	ids := map[string]bool{}
	var conocidos []Juego
	for _, j := range c.Juegos {
		reID := plataformas[j.Plataforma]
		if reID == nil {
			continue // de una versión más nueva del launcher
		}
		conocidos = append(conocidos, j)
		if !reID.MatchString(j.ID) || ids[j.ID] || j.Nombre == "" {
			return nil, mal
		}
		ids[j.ID] = true
		nombres := map[string]bool{}
		for _, a := range j.Archivos {
			if !reCpk.MatchString(a.Nombre) || nombres[a.Nombre] || !a.Original.bien() || !a.Resultado.bien() || !a.Parche.bien() ||
				!reParche.MatchString(a.Parche.Nombre) || !strings.HasPrefix(a.Parche.URL, Origen) || strings.Contains(a.Parche.URL, "..") {
				return nil, mal
			}
			nombres[a.Nombre] = true
			for _, h := range a.Anteriores {
				if !h.bien() {
					return nil, mal
				}
			}
		}
	}
	if c.Juegos = conocidos; len(conocidos) == 0 {
		return nil, mal
	}
	return &c, nil
}

func (c *Catalogo) Juego(id string) *Juego {
	for i := range c.Juegos {
		if c.Juegos[i].ID == id {
			return &c.Juegos[i]
		}
	}
	return nil
}
