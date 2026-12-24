package nucleo

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Raices devuelve, de una carpeta cualquiera de Vita3K, las que pueden contener ux0.
func raices(c string) []string {
	l := []string{c}
	if p := prefPath(c); p != "" {
		l = append(l, p)
	}
	return append(l, filepath.Join(c, "portable", "fs"), filepath.Join(c, "Vita3K"), filepath.Join(c, "vita"), filepath.Join(c, "fs"))
}

// DesdeCarpeta busca los juegos en la carpeta de Vita3K, la de datos, ux0, app,
// la del juego o data. Devuelve id -> carpeta data.
func (c *Catalogo) DesdeCarpeta(dir string) map[string]string {
	res := map[string]string{}
	if dir == "" {
		return res
	}
	dir = filepath.Clean(dir)
	for _, r := range raices(dir) {
		for _, j := range c.Juegos {
			if res[j.ID] != "" {
				continue
			}
			for _, s := range []string{filepath.Join("ux0", "app", j.ID, "data"), filepath.Join("app", j.ID, "data"), filepath.Join(j.ID, "data"), "data", ""} {
				d := filepath.Join(r, s)
				if !strings.EqualFold(filepath.Base(d), "data") || !strings.EqualFold(filepath.Base(filepath.Dir(d)), j.ID) {
					continue
				}
				if l, _ := filepath.Glob(filepath.Join(escapar(d), "*.cpk*")); len(l) > 0 {
					res[j.ID] = d
					break
				}
			}
		}
	}
	return res
}

func escapar(s string) string {
	if runtime.GOOS == "windows" {
		return strings.ReplaceAll(s, "[", "[[]")
	}
	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "*", `\*`, "?", `\?`).Replace(s)
}

func prefPath(c string) string {
	b, err := os.ReadFile(filepath.Join(c, "config.yml"))
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "pref-path:"); ok {
			v = strings.TrimSpace(v)
			if len(v) > 1 && v[0] == '"' {
				v = strings.ReplaceAll(strings.Trim(v, `"`), `\\`, `\`)
			}
			v = strings.Trim(v, "'")
			if v == "" {
				return ""
			}
			if !filepath.IsAbs(v) {
				v = filepath.Join(c, v)
			}
			return v
		}
	}
	return ""
}

// Sitios donde Vita3K guarda sus datos o su configuración en cada sistema.
func sitios() []string {
	casa, _ := os.UserHomeDir()
	conf, _ := os.UserConfigDir()
	l := []string{filepath.Join(conf, "Vita3K", "Vita3K"), filepath.Join(conf, "Vita3K")}
	switch runtime.GOOS {
	case "windows":
		l = append(l, filepath.Join(os.Getenv("LOCALAPPDATA"), "Vita3K"), filepath.Join(casa, "emudeck", "EmulationStation-DE", "Emulators", "Vita3K"))
	case "linux":
		datos := os.Getenv("XDG_DATA_HOME")
		if datos == "" {
			datos = filepath.Join(casa, ".local", "share")
		}
		l = append(l, filepath.Join(datos, "Vita3K", "Vita3K"), filepath.Join(datos, "Vita3K"), filepath.Join(casa, "Applications", "Vita3K"), filepath.Join(casa, "Emulation", "storage", "vita3k"))
	}
	return l
}

var saltar = map[string]bool{"windows": true, "$recycle.bin": true, "system volume information": true, "node_modules": true, "appdata": true,
	"programdata": true, ".git": true, "windowsapps": true, "ux0": true, "library": true, "proc": true, "sys": true, "dev": true, "snap": true}

// Buscar mira los sitios normales y después recorre los discos, con límite de tiempo.
func (c *Catalogo) Buscar(limite time.Duration, encontrado func(id, data string)) {
	visto := map[string]bool{}
	mira := func(dir string) {
		for id, d := range c.DesdeCarpeta(dir) {
			k := d
			if r, err := filepath.EvalSymlinks(d); err == nil {
				k = r
			}
			if runtime.GOOS != "linux" {
				k = strings.ToLower(k)
			}
			if !visto[k] {
				visto[k] = true
				encontrado(id, d)
			}
		}
	}
	for _, s := range sitios() {
		mira(s)
	}
	type nodo struct {
		dir   string
		fondo int
	}
	casa, _ := os.UserHomeDir()
	cola := []nodo{{casa, 4}}
	for _, u := range Unidades() {
		cola = append(cola, nodo{u, 5})
	}
	fin := time.Now().Add(limite)
	for len(cola) > 0 && time.Now().Before(fin) {
		a := cola[0]
		cola = cola[1:]
		l, err := os.ReadDir(a.dir)
		if err != nil {
			continue
		}
		hay := false
		for _, x := range l {
			n := strings.ToLower(x.Name())
			if strings.HasPrefix(n, "vita3k") || n == "ux0" {
				hay = true
			}
			if a.fondo > 0 && x.IsDir() && !saltar[n] && (runtime.GOOS == "windows" || !strings.HasPrefix(n, ".")) {
				cola = append(cola, nodo{filepath.Join(a.dir, x.Name()), a.fondo - 1})
			}
		}
		if hay {
			mira(a.dir)
		}
	}
}

func Unidades() []string {
	var l []string
	switch runtime.GOOS {
	case "windows":
		for d := 'A'; d <= 'Z'; d++ {
			if r := string(d) + `:\`; fija(r) {
				l = append(l, r)
			}
		}
	case "darwin":
		l, _ = filepath.Glob("/Volumes/*")
	default:
		l = append(l, "/opt")
		for _, p := range []string{"/run/media/*/*", "/media/*/*", "/mnt/*"} {
			m, _ := filepath.Glob(p)
			l = append(l, m...)
		}
	}
	return l
}
