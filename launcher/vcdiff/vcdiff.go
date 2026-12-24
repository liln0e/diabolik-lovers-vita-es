// Paquete vcdiff aplica parches VCDIFF (RFC 3284) sin compresión secundaria,
// como los que crea xdelta3 con «-S none -A».
package vcdiff

import (
	"bufio"
	"errors"
	"hash/adler32"
	"io"
)

// Roto indica que el parche está dañado o usa algo que no se admite.
var Roto = errors.New("parche dañado")

const (
	noop = iota
	add
	run
	copia
)

type instr struct{ tipo, tam, modo byte }

var tabla [256][2]instr

// Tabla de instrucciones por defecto, apartado 5.6 del RFC.
func init() {
	i := 0
	pon := func(a, b instr) { tabla[i] = [2]instr{a, b}; i++ }
	pon(instr{run, 0, 0}, instr{})
	for s := 0; s <= 17; s++ {
		pon(instr{add, byte(s), 0}, instr{})
	}
	for m := 0; m <= 8; m++ {
		pon(instr{copia, 0, byte(m)}, instr{})
		for s := 4; s <= 18; s++ {
			pon(instr{copia, byte(s), byte(m)}, instr{})
		}
	}
	for m := 0; m <= 5; m++ {
		for a := 1; a <= 4; a++ {
			for c := 4; c <= 6; c++ {
				pon(instr{add, byte(a), 0}, instr{copia, byte(c), byte(m)})
			}
		}
	}
	for m := 6; m <= 8; m++ {
		for a := 1; a <= 4; a++ {
			pon(instr{add, byte(a), 0}, instr{copia, 4, byte(m)})
		}
	}
	for m := 0; m <= 8; m++ {
		pon(instr{copia, 4, byte(m)}, instr{add, 1, 0})
	}
}

func numero(r io.ByteReader) (int64, error) {
	var v int64
	for i := 0; i < 9; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, Roto
		}
		v = v<<7 | int64(b&127)
		if b&128 == 0 {
			return v, nil
		}
	}
	return 0, Roto
}

type trozo struct {
	b []byte
	p int
}

func (t *trozo) ReadByte() (byte, error) {
	if t.p >= len(t.b) {
		return 0, Roto
	}
	t.p++
	return t.b[t.p-1], nil
}

// Aplicar lee el original (de tamaño tam) y el parche, y entrega el resultado
// a sale por ventanas. La memoria usada depende de la ventana, no del juego.
func Aplicar(original io.ReaderAt, tam int64, parche io.Reader, sale func([]byte) error) error {
	r := bufio.NewReaderSize(parche, 1<<20)
	var cab [5]byte
	if _, err := io.ReadFull(r, cab[:]); err != nil || cab[0] != 0xD6 || cab[1] != 0xC3 || cab[2] != 0xC4 || cab[3] != 0 || cab[4]&3 != 0 {
		return Roto
	}
	if cab[4]&4 != 0 {
		n, err := numero(r)
		if err != nil {
			return err
		}
		if _, err := io.CopyN(io.Discard, r, n); err != nil {
			return Roto
		}
	}
	var dst, sec []byte
	var cerca [4]int64
	var igual [768]int64
	for {
		w, err := r.ReadByte()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if w&2 != 0 {
			return Roto
		}
		var n [7]int64 // srcTam srcPos delta destino datos instrucciones direcciones
		for i := range n {
			if i < 2 && w&1 == 0 {
				continue
			}
			if i == 4 {
				if b, err := r.ReadByte(); err != nil || b != 0 {
					return Roto
				}
			}
			if n[i], err = numero(r); err != nil {
				return err
			}
		}
		srcTam, srcPos, largo := n[0], n[1], n[3]
		if largo > 1<<28 || n[4] > 1<<28 || n[5] > 1<<28 || n[6] > 1<<28 || srcPos > tam || srcTam > tam-srcPos {
			return Roto
		}
		var suma uint32
		if w&4 != 0 {
			for i := 0; i < 4; i++ {
				b, err := r.ReadByte()
				if err != nil {
					return Roto
				}
				suma = suma<<8 | uint32(b)
			}
		}
		if total := int(n[4] + n[5] + n[6]); cap(sec) < total {
			sec = make([]byte, total)
		} else {
			sec = sec[:total]
		}
		if cap(dst) < int(largo) {
			dst = make([]byte, largo)
		} else {
			dst = dst[:largo]
		}
		if _, err := io.ReadFull(r, sec); err != nil {
			return Roto
		}
		datos := sec[:n[4]]
		ins := &trozo{b: sec[n[4] : n[4]+n[5]]}
		dirs := &trozo{b: sec[n[4]+n[5]:]}
		cerca, igual = [4]int64{}, [768]int64{}
		sig, t := 0, 0
		for ins.p < len(ins.b) {
			op := tabla[ins.b[ins.p]]
			ins.p++
			for _, q := range op {
				if q.tipo == noop {
					continue
				}
				z := int64(q.tam)
				if z == 0 {
					if z, err = numero(ins); err != nil {
						return err
					}
				}
				if z > largo-int64(t) {
					return Roto
				}
				k := int(z)
				switch q.tipo {
				case add:
					if k > len(datos) {
						return Roto
					}
					copy(dst[t:], datos[:k])
					datos = datos[k:]
					t += k
				case run:
					if len(datos) == 0 {
						return Roto
					}
					for j := t; j < t+k; j++ {
						dst[j] = datos[0]
					}
					datos = datos[1:]
					t += k
				case copia:
					aqui := srcTam + int64(t)
					var d int64
					if q.modo < 6 {
						if d, err = numero(dirs); err != nil {
							return err
						}
						if q.modo == 1 {
							d = aqui - d
						} else if q.modo > 1 {
							d += cerca[q.modo-2]
						}
					} else {
						b, err := dirs.ReadByte()
						if err != nil {
							return err
						}
						d = igual[int(q.modo-6)*256+int(b)]
					}
					if d < 0 || d >= aqui {
						return Roto
					}
					cerca[sig] = d
					sig = (sig + 1) & 3
					igual[d%768] = d
					if d < srcTam {
						m := int(min(int64(k), srcTam-d))
						if l, err := original.ReadAt(dst[t:t+m], srcPos+d); l < m {
							if err == nil || err == io.EOF {
								err = io.ErrUnexpectedEOF
							}
							return err
						}
						t += m
						k -= m
						d += int64(m)
					}
					if k > 0 {
						o := int(d - srcTam)
						if t-o >= k {
							copy(dst[t:t+k], dst[o:o+k])
						} else {
							for j := 0; j < k; j++ {
								dst[t+j] = dst[o+j]
							}
						}
						t += k
					}
				}
			}
		}
		if t != int(largo) || w&4 != 0 && adler32.Checksum(dst) != suma {
			return Roto
		}
		if err := sale(dst); err != nil {
			return err
		}
	}
}
