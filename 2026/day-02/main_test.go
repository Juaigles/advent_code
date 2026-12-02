package main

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
