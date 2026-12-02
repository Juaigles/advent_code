// Genera la carpeta de un día a partir de la plantilla.
//
//	go run ./cmd/new            -> año y día de hoy
//	go run ./cmd/new 5          -> día 5 del año actual
//	go run ./cmd/new 2025 5     -> día 5 de 2025
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const mainTmpl = `package main

import (
	"fmt"

	"advent_code/internal/aoc"
)

func part1(input string) int {
	lines := aoc.Lines(input)
	_ = lines
	return 0
}

func part2(input string) int {
	lines := aoc.Lines(input)
	_ = lines
	return 0
}

func main() {
	input := aoc.ReadInput("input.txt")
	fmt.Println("Parte 1:", part1(input))
	fmt.Println("Parte 2:", part2(input))
}
`

const testTmpl = `package main

import (
	"strings"
	"testing"

	"advent_code/internal/aoc"
)

// example carga example.txt y para el test si aún no has pegado el ejemplo.
func example(t *testing.T) string {
	t.Helper()
	input := aoc.ReadInput("example.txt")
	if strings.TrimSpace(input) == "" {
		t.Fatal("example.txt está vacío: pega el ejemplo del enunciado")
	}
	return input
}

func TestPart1(t *testing.T) {
	want := -1 // TODO: pon el resultado del ejemplo del enunciado
	if got := part1(example(t)); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("quita esta línea cuando tengas la parte 2")
	want := -1 // TODO: pon el resultado del ejemplo del enunciado
	if got := part2(example(t)); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
`

func main() {
	now := time.Now()
	year, day := now.Year(), now.Day()
	args := os.Args[1:]
	var err error
	switch len(args) {
	case 1:
		day, err = strconv.Atoi(args[0])
	case 2:
		if year, err = strconv.Atoi(args[0]); err == nil {
			day, err = strconv.Atoi(args[1])
		}
	}
	if err != nil || day < 1 || day > 25 {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/new [año] [día]")
		os.Exit(1)
	}

	dir := filepath.Join(strconv.Itoa(year), fmt.Sprintf("day-%02d", day))
	if _, err := os.Stat(filepath.Join(dir, "main.go")); err == nil {
		fmt.Println("ya existe:", dir)
		return
	}
	must(os.MkdirAll(dir, 0o755))
	files := map[string]string{
		"main.go":      mainTmpl,
		"main_test.go": testTmpl,
		"input.txt":    "",
		"example.txt":  "",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			continue // no pisar inputs ni ejemplos que ya hayas pegado
		}
		must(os.WriteFile(path, []byte(content), 0o644))
	}
	fmt.Printf("creado %s\nenunciado: https://adventofcode.com/%d/day/%d\n", dir, year, day)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
