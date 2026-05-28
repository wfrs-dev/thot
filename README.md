# thot

```
┌──────────┬─────────────────────────────┐
│ ┏┳┓┓     │                             │
│  ┃ ┣┓┏┓╋ │ Aplicación CLI minimalista  │
│  ┻ ┛┗┗┛┗ │ para practicar mecanografía │
└──────────┴─────────────────────────────┘
```

**thot** es una aplicación CLI minimalista para practicar mecanografía directamente en la terminal. Escribe palabras generadas aleatoriamente de un diccionario incorporado y obtén métricas en tiempo real de velocidad (WPM), precisión y errores.

## Características

- **Dos idiomas:** español (`spa`) e inglés (`eng`) — más de 600k y 450k palabras respectivamente.
- **Filtro regex:** selecciona solo palabras que coincidan con un patrón (ej. `^.....$` para palabras de 5 letras).
- **Estadísticas en vivo:** tiempo transcurrido, WPM, errores totales y precisión.
- **Feedback visual:** letras correctas en verde, incorrectas en rojo, pendientes en gris, cursor resaltado.
- **Reporte final:** al completar la prueba muestra las letras que más se te complicaron.
- **Diccionarios embebidos:** no requiere archivos externos, todo va dentro del binario.

## Instalación

### Con Go

```bash
go install gitlab.com/wfrsgo/thot/cmd/thot@latest
```

### Binarios precompilados

Descarga la última versión desde [GitLab Releases](https://gitlab.com/wfrsgo/thot/-/releases).

### Compilar desde fuente

```bash
git clone https://gitlab.com/wfrsgo/thot.git
cd thot
task build           # compila para el SO actual
task build-linux     # cross-compile para Linux amd64
task build-windows   # cross-compile para Windows amd64
```

Los binarios se generan en `dist/`.

## Uso

```bash
thot [flags]
```

| Flag | Tipo | Defecto | Descripción |
|------|------|---------|-------------|
| `--lang` | `string` | `spa` | Idioma: `spa` (español) o `eng` (inglés) |
| `--words` | `int` | `20` | Número de palabras a generar (mínimo 20) |
| `--regex` | `string` | `.+` | Expresión regular para filtrar palabras |

### Ejemplos

```bash
# 20 palabras en español
thot

# 50 palabras en inglés
thot --lang eng --words 50

# Solo palabras de 5 letras en español
thot --regex '^.....$'

# 30 palabras en inglés que empiecen con "th"
thot --lang eng --words 30 --regex '^th'
```

### Controles

- **Teclas alfanuméricas / Espacio** — escribir
- **Backspace** — borrar carácter anterior
- **Esc** o **Ctrl+C** — salir

## Cómo funciona

1. El lector (`internal/reader`) selecciona palabras aleatorias del diccionario usando **muestreo de depósito** (reservoir sampling, algoritmo R). Permite elegir N palabras sin cargar todo el diccionario en memoria.
2. El modelo TUI (`internal/tui`) basado en [Bubble Tea](https://github.com/charmbracelet/bubbletea) maneja la entrada del usuario y renderiza la interfaz.
3. Las estadísticas (WPM, precisión, errores) se actualizan cada segundo.
4. Al completar la prueba, se muestra un desglose de las letras donde más errores se cometieron.

## Tecnologías

- **[Go](https://go.dev/)** 1.25+
- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** — framework de TUI
- **[Lipgloss](https://github.com/charmbracelet/lipgloss)** — estilos de terminal

## Desarrollo

```bash
task run    # ejecutar directamente con go run
task build  # compilar para la plataforma actual
```

## Licencia

MIT
