# Advent of Code en Go

Soluciones diarias de [Advent of Code](https://adventofcode.com).

## Estructura

```
advent_code/
├── cmd/new/          generador de días
├── internal/aoc/     utilidades: ReadInput, Lines, Blocks, Ints, Atoi, Grid
└── 2026/
    └── day-01/ … day-12/
        ├── main.go       part1 / part2
        ├── main_test.go  tests con el ejemplo del enunciado
        ├── example.txt   ejemplo del enunciado
        └── input.txt     tu input (no se sube a git)
```

## Flujo diario

```sh
go run ./cmd/new           # crea la carpeta del día de hoy (o: go run ./cmd/new 2026 3)
# pega el ejemplo en example.txt y tu input en input.txt
go test ./2026/day-03       # comprueba con el ejemplo
go run  ./2026/day-03       # resuelve con tu input
```
