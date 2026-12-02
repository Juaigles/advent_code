# Go para quien viene de JS/TS — lo justo para ir rápido

## 1. El modelo mental en 8 frases

1. Go es **compilado y con tipos estáticos**, como TS en modo `strict`, pero los tipos existen en tiempo de ejecución.
2. **No hay clases**: hay `struct` (datos) + métodos asociados. No hay herencia; se compone.
3. **No hay excepciones**: las funciones devuelven `(valor, error)` y tú compruebas `if err != nil`.
4. **No hay `undefined` ni `null` en valores**: toda variable nace con su *valor cero* (`0`, `""`, `false`, `nil` en punteros/slices/maps).
5. Una variable o import **sin usar es un error de compilación**. Usa `_` para descartar.
6. Mayúscula inicial = **exportado** (público): `aoc.Lines` sí, `aoc.lines` no.
7. Solo hay un bucle: `for`. Sirve de `for`, `while` y `for...of`.
8. `gofmt` decide el formato. No hay discusión de estilo (tabs, llaves en la misma línea).

## 2. Chuleta JS/TS → Go

| JS / TS | Go |
|---|---|
| `let x = 5` | `x := 5` (dentro de funciones) |
| `let x: number` | `var x int` (vale `0`) |
| `const N = 10` | `const N = 10` |
| `number` | `int`, `int64`, `float64` (son tipos distintos; convierte con `float64(x)`) |
| `7 / 2 === 3.5` | `7 / 2 == 3` (entre `int` es **división entera**) |
| `string` | `string` (bytes UTF-8, inmutable) |
| `"a" + 1` | error: convierte con `strconv.Itoa(1)` o `fmt.Sprint(1)` |
| `` `hola ${n}` `` | `fmt.Sprintf("hola %d", n)` (`%v` vale para todo) |
| `number[]` | `[]int` (slice) |
| `arr.push(x)` | `s = append(s, x)` (**reasigna siempre**) |
| `arr.length` | `len(s)` |
| `arr.slice(1, 3)` | `s[1:3]` (comparte memoria con `s`) |
| `Map<string, number>` | `map[string]int` |
| `m.get(k) ?? 0` | `m[k]` (devuelve el valor cero si no existe) |
| `m.has(k)` | `v, ok := m[k]` |
| `Set<string>` | `map[string]bool` o `map[string]struct{}` |
| `for (const x of arr)` | `for _, x := range s` |
| `for (let i = 0; i < n; i++)` | `for i := range n` o `for i := 0; i < n; i++` |
| `while (cond)` | `for cond { }` |
| `arr.map(f)` / `filter` | un bucle `for` (es lo idiomático) |
| `arr.sort((a,b)=>a-b)` | `slices.Sort(s)` / `slices.SortFunc(s, func(a, b T) int {...})` |
| `Math.max(...arr)` | `slices.Max(s)`; entre dos: `max(a, b)` |
| `Math.abs(x)` | para `int` no hay: escribe `if x < 0 { x = -x }` |
| `str.split(",")` | `strings.Split(s, ",")` |
| `str.split(/\s+/)` | `strings.Fields(s)` |
| `str.trim()` | `strings.TrimSpace(s)` |
| `parseInt(s)` | `n, err := strconv.Atoi(s)` (o `aoc.Atoi`) |
| `type P = {x: number, y: number}` | `type P struct{ X, Y int }` |
| `interface` de TS | `interface` de Go, pero **se cumple sin declararlo** (duck typing) |
| `try { } catch (e) { }` | `v, err := f(); if err != nil { ... }` |
| `throw new Error("x")` | `return fmt.Errorf("x: %w", err)` / en puzzles, `panic(err)` |
| `console.log(obj)` | `fmt.Println(x)` / `fmt.Printf("%+v\n", obj)` |
| `async/await` | goroutines (`go f()`) + channels (no los necesitas para AoC) |

## 3. Las trampas que muerden a la gente de JS

- **`append` puede compartir memoria.** `b := a[:2]; b = append(b, 9)` puede sobrescribir `a[2]`.
  Para copiar de verdad: `c := slices.Clone(a)`.
- **Los maps se recorren en orden aleatorio.** Si necesitas orden, saca las claves y ordénalas.
- **`s[i]` en un string da un `byte`, no un carácter.** En AoC el input es ASCII, así que
  `s[i] - '0'` convierte un dígito a número. Para Unicode: `for _, r := range s` (runes).
- **Los `struct` y arrays se copian al asignarlos o pasarlos** (como si hicieras `structuredClone`).
  Para modificar el original, usa un puntero: `func (p *Punto) Mover()`.
- **Los slices y maps no se copian**: se pasa una referencia a los mismos datos.
- **Overflow de `int`**: es de 64 bits, pero en AoC algunos números se pasan.
  Si salen resultados negativos raros, ese es el motivo.
- **Un `map` declarado con `var m map[string]int` es `nil`**: leer funciona, escribir hace panic.
  Créalo con `m := map[string]int{}` o `make(map[string]int)`.
- **Un struct sirve como clave de map** si sus campos son comparables:
  `visited := map[P]bool{}` es lo idiomático para posiciones en cuadrículas, sin
  convertirlas en string `"x,y"` como en JS.

## 4. Patrones que usarás casi todos los días en AoC

```go
// Recorrer líneas y extraer números
for _, line := range aoc.Lines(input) {
    nums := aoc.Ints(line) // "Move 3 from 1 to 2" -> [3 1 2]
}

// Cuadrícula con direcciones
type P struct{ R, C int }
dirs := []P{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
g := aoc.Grid(input)
inside := func(p P) bool { return p.R >= 0 && p.R < len(g) && p.C >= 0 && p.C < len(g[0]) }

// Contar ocurrencias
count := map[string]int{}
count["a"]++ // no hace falta inicializar: el valor cero es 0

// BFS con una cola
queue := []P{start}
seen := map[P]bool{start: true}
for len(queue) > 0 {
    cur := queue[0]
    queue = queue[1:]
    // ...
}
```

## 5. Comandos que necesitas

```sh
go run ./2026/day-03        # ejecutar
go test ./2026/day-03       # tests con el ejemplo
go test -v -run Part1 ./2026/day-03   # solo un test, mostrando la salida
go doc strings              # documentación de un paquete, sin salir de la terminal
go doc strings.Fields       # documentación de una función concreta
go vet ./...                # errores típicos que compilan pero están mal
```

## 6. Helix en 2 minutos

Helix funciona al revés que Vim: **primero seleccionas, luego actúas** (`w` selecciona una
palabra, `d` la borra). Haz el tutorial una vez: `hx --tutor`.

| Tecla | Acción |
|---|---|
| `i` / `Esc` | entrar / salir de modo insertar |
| `:w` / `:q` / `:wq` | guardar / salir / ambos |
| `Espacio f` | buscar archivo |
| `Espacio /` | buscar texto en el proyecto |
| `Espacio k` | documentación de lo que hay bajo el cursor (gopls) |
| `g d` | ir a la definición · `Ctrl-o` volver |
| `Espacio a` | acciones de código (p. ej. añadir import) |
| `Espacio r` | renombrar símbolo |
| `] d` / `[ d` | siguiente / anterior error |
| `Espacio d` | lista de errores del archivo |
| `x` | seleccionar línea · `d` borrar · `y` copiar · `p` pegar |
| `u` / `U` | deshacer / rehacer |
| `:sh go test ./2026/day-03` | ejecutar un comando sin salir del editor |

Helix formatea con `gofmt` (vía gopls) al guardar.

## 7. Dónde consultar dudas

**Para aprender (en este orden):**
1. [A Tour of Go](https://go.dev/tour/) — interactivo, unas 2–3 h. Es lo primero.
2. [Go by Example](https://gobyexample.com) — un ejemplo corto por concepto. Ideal para consultar.
3. [Effective Go](https://go.dev/doc/effective_go) — cómo se escribe Go idiomático.

**Para consultar mientras programas:**
- [pkg.go.dev/std](https://pkg.go.dev/std) — documentación de la librería estándar
  (`strings`, `strconv`, `slices`, `maps`, `sort`, `math`).
- `go doc` en la terminal, o `Espacio k` en Helix.
- [Go Playground](https://go.dev/play/) — probar un fragmento suelto, como un REPL.
- **Este Claude**: abre `claude` en esta carpeta y pregunta. Está configurado
  (`CLAUDE.md`) para darte pistas en vez de soluciones.

**Comunidad:**
- [r/golang](https://www.reddit.com/r/golang/) y el canal `#newbies` del [Gophers Slack](https://invite.slack.golangbridge.org/).
- [r/adventofcode](https://www.reddit.com/r/adventofcode/) — hilo de soluciones de cada día
  (míralo *después* de resolverlo, para ver cómo lo hizo otra gente en Go).
