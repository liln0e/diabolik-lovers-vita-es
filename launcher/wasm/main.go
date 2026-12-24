//go:build js && wasm

// Motor del parche para el navegador: lo usa web/obrero.js.
package main

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"hash/crc32"
	"io"
	"syscall/js"

	"dlcastellano/vcdiff"
)

const (
	trozo   = 2 << 20   // para leer seguido
	bloque  = 256 << 10 // el parche salta mucho por el original: 64 MB de
	bloques = 256       // memoria reciente evitan releerlo una y otra vez
)

// lector lee un File de JavaScript a trozos: leer(pos, n) devuelve un Uint8Array.
type lector struct {
	leer js.Value
	tam  int64
	hay  map[int64]*list.Element
	uso  list.List
}
type guardado struct {
	pos int64
	d   []byte
}

func (l *lector) pide(pos int64, d []byte) (n int, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = errors.New("lectura")
		}
	}()
	return js.CopyBytesToGo(d, l.leer.Invoke(float64(pos), len(d))), nil
}

func (l *lector) ReadAt(p []byte, pos int64) (int, error) {
	if l.hay == nil {
		l.hay = map[int64]*list.Element{}
	}
	hecho := 0
	for hecho < len(p) && pos < l.tam {
		ini := pos - pos%bloque
		e := l.hay[ini]
		if e == nil {
			g := &guardado{}
			if l.uso.Len() < bloques {
				g.d = make([]byte, bloque)
			} else {
				g = l.uso.Remove(l.uso.Back()).(*guardado)
				delete(l.hay, g.pos)
			}
			g.pos, g.d = ini, g.d[:min(bloque, l.tam-ini)]
			if n, err := l.pide(ini, g.d); err != nil || n != len(g.d) {
				return hecho, errors.New("lectura")
			}
			e = l.uso.PushFront(g)
			l.hay[ini] = e
		} else {
			l.uso.MoveToFront(e)
		}
		n := copy(p[hecho:], e.Value.(*guardado).d[pos-ini:])
		hecho += n
		pos += int64(n)
	}
	if hecho < len(p) {
		return hecho, io.EOF
	}
	return hecho, nil
}

func espera(v js.Value) (js.Value, error) {
	if v.Type() != js.TypeObject || v.Get("then").Type() != js.TypeFunction {
		return v, nil
	}
	c := make(chan error, 1)
	var r js.Value
	bien := js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) > 0 {
			r = a[0]
		}
		c <- nil
		return nil
	})
	mal := js.FuncOf(func(_ js.Value, a []js.Value) any { c <- errors.New(a[0].Get("name").String()); return nil })
	defer bien.Release()
	defer mal.Release()
	v.Call("then", bien, mal)
	return r, <-c
}

func promesa(f func() (any, error)) any {
	var h js.Func
	h = js.FuncOf(func(_ js.Value, a []js.Value) any {
		go func() {
			defer h.Release()
			v, err := f()
			if err != nil {
				a[1].Invoke(js.Global().Get("Error").New(err.Error()))
				return
			}
			a[0].Invoke(v)
		}()
		return nil
	})
	return js.Global().Get("Promise").New(h)
}

func hexa(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)) }

func main() {
	// dlSha(leer, tam, avance) -> Promise<sha256>
	js.Global().Set("dlSha", js.FuncOf(func(_ js.Value, a []js.Value) any {
		l := &lector{leer: a[0], tam: int64(a[1].Float())}
		return promesa(func() (any, error) {
			h, b := sha256.New(), make([]byte, trozo)
			for pos := int64(0); pos < l.tam; {
				d := b[:min(int64(trozo), l.tam-pos)]
				if n, err := l.pide(pos, d); err != nil || n != len(d) {
					return nil, errors.New("lectura")
				}
				h.Write(d)
				pos += int64(len(d))
				if _, err := espera(a[2].Invoke(float64(pos))); err != nil {
					return nil, err
				}
			}
			return hexa(h), nil
		})
	}))
	// dlParche(leer, tam, parche, escribir) -> Promise<[sha256, crc32] del resultado>
	js.Global().Set("dlParche", js.FuncOf(func(_ js.Value, a []js.Value) any {
		l := &lector{leer: a[0], tam: int64(a[1].Float())}
		x := make([]byte, a[2].Length())
		js.CopyBytesToGo(x, a[2])
		return promesa(func() (any, error) {
			h, c := sha256.New(), crc32.NewIEEE()
			err := vcdiff.Aplicar(l, l.tam, &memoria{x}, func(d []byte) error {
				h.Write(d)
				c.Write(d)
				u := js.Global().Get("Uint8Array").New(len(d))
				js.CopyBytesToJS(u, d)
				_, err := espera(a[3].Invoke(u))
				return err
			})
			if err == vcdiff.Roto {
				return nil, errors.New("roto")
			}
			if err != nil {
				return nil, err
			}
			return []any{hexa(h), float64(c.Sum32())}, nil
		})
	}))
	js.Global().Call("dlListo")
	select {}
}

type memoria struct{ b []byte }

func (m *memoria) Read(p []byte) (int, error) {
	if len(m.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p, m.b)
	m.b = m.b[n:]
	return n, nil
}
