package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func loadInput() string {
	data, err := os.ReadFile("../input.txt")
	if err != nil {
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	return input
}

func loop(input string, sequence []byte) int {
	var count = 0
	pos := 0 // posición actual del robot en sequence: empieza en rojo

	for j := 0; j < len(input); j++ {
		l := slices.Index(sequence, input[j]) // posición del color destino

		if l > pos {
			// el destino está por delante en el ciclo: avanzar la diferencia
			count += l - pos
		} else {
			// mismo color o por detrás: completar la vuelta (6 - pos) y avanzar l
			count += 6 - pos + l
		}

		pos = l // el robot ahora está en el color destino
	}
	return count
}

func main() {
	var sequence = []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	var input = loadInput()
	var result = loop(input, sequence)
	fmt.Println(result)
}
