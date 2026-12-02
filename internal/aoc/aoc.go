// Package aoc contiene utilidades compartidas para leer y parsear inputs.
package aoc

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// ReadInput lee un fichero (p. ej. "input.txt") situado en la carpeta del
// día que llama, sin importar desde dónde se ejecute `go run`.
func ReadInput(name string) string {
	_, caller, _, ok := runtime.Caller(1)
	path := name
	if ok {
		path = filepath.Join(filepath.Dir(caller), name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// Lines divide el input en líneas, ignorando el salto final.
func Lines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// Blocks divide el input en bloques separados por una línea vacía.
func Blocks(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n\n")
}

// Atoi convierte a int y hace panic si falla (cómodo para puzzles).
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

// Ints extrae todos los enteros (con signo) de una cadena.
func Ints(s string) []int {
	var out []int
	f := strings.FieldsFunc(s, func(r rune) bool {
		return !(r == '-' || (r >= '0' && r <= '9'))
	})
	for _, w := range f {
		if n, err := strconv.Atoi(w); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// Grid convierte el input en una matriz de bytes.
func Grid(s string) [][]byte {
	lines := Lines(s)
	g := make([][]byte, len(lines))
	for i, l := range lines {
		g[i] = []byte(l)
	}
	return g
}
