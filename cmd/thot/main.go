package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"gitlab.com/wfrsgo/thot/internal/reader"
	"gitlab.com/wfrsgo/thot/internal/tui"
)

var lang string
var cantidad int
var regex string

func main() {
	flag.StringVar(&lang, "lang", "spa", "lenguaje para las palabras (spa|eng)")
	flag.IntVar(&cantidad, "words", 20, "cantidad de palabras a generar")
	flag.StringVar(&regex, "regex", `.+`, "regex para filtrar las palabras")

	flag.Usage = func() {
		fmt.Println(tui.Header)
		fmt.Println("Uso: thot [flags]")
		flag.PrintDefaults()
	}

	flag.Parse()

	if lang != "spa" && lang != "eng" {
		fmt.Println(tui.Style("error").Render("Error: lenguaje no válido (spa|eng)"))
		os.Exit(1)
	}

	if cantidad < 20 {
		fmt.Println(tui.Style("error").Render("Error: --words debe ser mayor que 20"))
		os.Exit(1)
	}

	palabras, err := reader.GetWords(reader.DicType(lang), regex, cantidad)
	if err != nil {
		fmt.Println(tui.Style("error").Render("Error al buscar palabras: " + err.Error()))
		os.Exit(2)
	}

	p := tea.NewProgram(tui.New(palabras))
	if _, err := p.Run(); err != nil {
		fmt.Printf("No se pudo iniciar la aplicación: %v", err)
		os.Exit(1)
	}
}
