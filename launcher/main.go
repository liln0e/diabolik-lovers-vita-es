// Launcher del parche en castellano de Diabolik Lovers: abre una página en el
// navegador, servida solo a este equipo, y hace el trabajo con los archivos.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"dlcastellano/nucleo"
)

//go:embed web/index.html web/estilo.css web/interfaz.js web/motor-app.js web/catalogo.json web/licencias.txt
var web embed.FS

func main() {
	ayuda := flag.String("ayudante", "", "uso interno")
	solo := flag.Bool("sin-navegador", false, "no abre el navegador; escribe la dirección")
	flag.Parse()
	if *ayuda != "" {
		os.Exit(ayudante(*ayuda))
	}
	b, _ := web.ReadFile("web/catalogo.json")
	c, err := nucleo.LeerCatalogo(b)
	if err != nil {
		panic(err)
	}
	pagina, _ := fs.Sub(web, "web")
	a := nuevaApp(c, pagina)
	url, err := a.servir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "No puedo abrir el launcher:", err)
		os.Exit(1)
	}
	if *solo {
		fmt.Println(url)
	} else if abrir(url) != nil {
		fmt.Println("Abre esta dirección en tu navegador:", url)
	}
	go a.preparar()
	a.esperar(3 * time.Minute)
}

func carpetaCache() string {
	d, err := os.UserCacheDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "dl-castellano")
}
