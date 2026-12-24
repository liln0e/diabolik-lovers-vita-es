// Crea juegos de mentira, con sus parches y su catálogo, para probar el launcher
// de principio a fin: mundo <carpeta> <dirección del servidor de parches>
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/adler32"
	"math/rand"
	"os"
	"path/filepath"

	n "dlcastellano/nucleo"
)

func num(v int) []byte {
	b := []byte{byte(v & 127)}
	for v >>= 7; v > 0; v >>= 7 {
		b = append([]byte{byte(v&127) | 128}, b...)
	}
	return b
}

// delta crea un VCDIFF con ventanas de 1 MB: copia del original, texto propio y relleno.
func delta(o []byte, texto string) (x, r []byte) {
	x = []byte{0xD6, 0xC3, 0xC4, 0, 0}
	for p := 0; p < len(o); p += 1 << 20 {
		s := o[p:min(p+1<<20, len(o))]
		datos := append([]byte(texto), 'z')
		ins := append(append(append([]byte{19}, num(len(s))...), 1), num(len(texto))...)
		ins = append(append(ins, 0), num(50)...)
		d := append(append([]byte{}, s...), texto...)
		for i := 0; i < 50; i++ {
			d = append(d, 'z')
		}
		c := append(num(len(d)), 0)
		c = append(append(append(c, num(len(datos))...), num(len(ins))...), num(1)...)
		c = binary.BigEndian.AppendUint32(c, adler32.Checksum(d))
		c = append(append(append(c, datos...), ins...), 0)
		x = append(append(append(append(x, 5), num(len(s))...), num(p)...), num(len(c))...)
		x = append(x, c...)
		r = append(r, d...)
	}
	return
}

func hu(b []byte) n.Huella {
	s := sha256.Sum256(b)
	return n.Huella{Bytes: int64(len(b)), SHA256: hex.EncodeToString(s[:])}
}

func main() {
	dir, url := os.Args[1], os.Args[2]
	r := rand.New(rand.NewSource(7))
	c := n.Catalogo{Formato: 1}
	nombres := []string{"Haunted Dark Bridal", "More, Blood", "Vandead Carnival", "Dark Fate", "Lunatic Parade", "Lost Eden"}
	for i, nom := range nombres {
		j := n.Juego{Numero: i + 1, Plataforma: "vita3k", ID: "PCSG9990" + string(rune('1'+i)), Nombre: nom, Version: "Prueba"}
		l := []string{"GAME.cpk"}
		if i == 4 {
			l = []string{"GAME.cpk", "STORY.cpk", "SYSTEM.cpk"}
		} else if i == 5 {
			l = []string{"STORY.cpk", "SYSTEM.cpk"}
		}
		for k, a := range l {
			o := make([]byte, 5<<20+i*10000+k*777)
			r.Read(o)
			x, es := delta(o, "Castellano: ñ á ¿? "+nom+a)
			p := j.ID + "-" + a + ".xdelta"
			d := filepath.Join(dir, "Vita3K datos", "ux0", "app", j.ID, "data")
			for f, b := range map[string][]byte{filepath.Join(d, a): o, filepath.Join(dir, "esperado", j.ID+a+".jp"): o,
				filepath.Join(dir, "esperado", j.ID+a+".es"): es, filepath.Join(dir, "web", "p", p): x} {
				os.MkdirAll(filepath.Dir(f), 0o755)
				if os.WriteFile(f, b, 0o644) != nil {
					panic(f)
				}
			}
			j.Archivos = append(j.Archivos, n.Archivo{Nombre: a, Original: hu(o), Resultado: hu(es), Parche: n.Parche{Huella: hu(x), Nombre: p, URL: url + "p/" + p}})
		}
		c.Juegos = append(c.Juegos, j)
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	os.WriteFile(filepath.Join(dir, "web", "catalogo.json"), b, 0o644)
}
