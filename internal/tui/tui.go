package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const header = `┌──────────┬─────────────────────────────┐
│ ┏┳┓┓     │                             │
│  ┃ ┣┓┏┓╋ │ Aplicación CLI minimalista  │
│  ┻ ┛┗┗┛┗ │ para practicar mecanografía │
└──────────┴─────────────────────────────┘`

type TUIModel struct {
	targetText    []rune
	typedText     []rune
	startTime     time.Time
	started       bool
	completed     bool
	wpm           int
	totalErrors   int
	errorByLetter map[rune]int
	termWidth     int
	first         bool
}

// Mensaje para el temporizador interno
type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func New(words []string) TUIModel {
	text := strings.Join(words, " ")
	return TUIModel{
		targetText:    []rune(text),
		typedText:     []rune{},
		errorByLetter: make(map[rune]int),
	}
}

func (m TUIModel) Init() tea.Cmd {
	// No iniciamos el reloj hasta que el usuario presione la primera tecla
	return nil
}

func (m TUIModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		return m, nil

	// Manejo de teclas
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit

		case tea.KeyBackspace:
			if m.completed {
				return m, nil
			}
			if len(m.typedText) > 0 && !m.completed {
				m.typedText = m.typedText[:len(m.typedText)-1]
			}

		case tea.KeyRunes, tea.KeySpace:
			if m.completed {
				return m, nil
			}

			// Iniciar el cronómetro con la primera tecla
			if !m.started {
				m.started = true
				m.startTime = time.Now()
			}

			var runePressed rune
			if msg.Type == tea.KeySpace {
				// Si se equivocó en un espacio, mostramos un `·` para que se note el error
				runePressed = ' '
			} else {
				runePressed = msg.Runes[0]
			}

			currentIndex := len(m.typedText)
			if currentIndex < len(m.targetText) {
				expectedRune := m.targetText[currentIndex]

				// Si la tecla pulsada NO es la correcta, registramos el error
				if runePressed != expectedRune {
					m.totalErrors++
					m.errorByLetter[expectedRune]++
				}
			}

			// Añadir al texto escrito si no nos hemos pasado del límite
			if len(m.typedText) < len(m.targetText) {
				m.typedText = append(m.typedText, runePressed)
			}

			// Comprobar si ha terminado
			if len(m.typedText) == len(m.targetText) {
				m.completed = true
				m.calculateWPM()
			}
		default:
			return m, nil
		}

	// Manejo del paso del tiempo para actualizar los WPM en vivo
	case tickMsg:
		if m.started && !m.completed {
			m.calculateWPM()

			// Volver a pedir otro tick en 1 segundo
			return m, tick()
		}
	}

	if m.started && len(m.typedText) == 1 {
		return m, tick()
	}

	return m, nil
}

func (m *TUIModel) calculateWPM() {
	if m.completed {
		return
	}

	elapsed := time.Since(m.startTime).Minutes()
	if elapsed <= 0 {
		return
	}
	// 1 palabra = 5 caracteres
	correctChars := 0
	for i, r := range m.typedText {
		if i < len(m.targetText) && r == m.targetText[i] {
			correctChars++
		}
	}
	words := float64(correctChars) / 5.0
	m.wpm = int(words / elapsed)
}

func (m *TUIModel) formatDuration(d time.Duration) string {
	seconds := int64(d.Seconds())

	t := time.Unix(seconds, 0).UTC()

	return t.Format("04:05")
}

func (m TUIModel) View() string {
	viewText := strings.Builder{}
	for i, r := range m.targetText {
		if i < len(m.typedText) {
			if m.typedText[i] == r {
				viewText.WriteString(Style("correct").Render(string(r)))
			} else {
				if r == ' ' {
					viewText.WriteString(Style("incorrect").Render("·"))
				} else {
					viewText.WriteString(Style("incorrect").Render(string(r)))
				}
			}
		} else if i == len(m.typedText) && !m.completed {
			viewText.WriteString(Style("cursor").Render(string(r)))
		} else {
			viewText.WriteString(Style("pending").Render(string(r)))
		}
	}

	var textInput string
	if m.termWidth > 0 {
		textInput = lipgloss.NewStyle().Width(m.termWidth - 4).Render(viewText.String())
	}

	// --- CÁLCULO DE PRECISIÓN ---
	accuracy := 100.0
	totalKeystrokes := len(m.typedText) + m.totalErrors
	if totalKeystrokes > 0 {
		accuracy = (float64(len(m.typedText)) / float64(totalKeystrokes)) * 100
	}

	// Renderizado básico de estadísticas
	stats := strings.Builder{}
	stats.WriteString(Style("stats").Bold(true).Render(fmt.Sprintf("[%s] ", m.formatDuration(time.Since(m.startTime)))))
	stats.WriteString(Style("stats").Bold(true).Render(fmt.Sprintf("[WPM: %d] ", m.wpm)))
	stats.WriteString(Style("stats").Bold(true).Render(fmt.Sprintf("[Errores: %d] ", m.totalErrors)))
	stats.WriteString(Style("stats").Bold(true).Render(fmt.Sprintf("[Precisión: %.1f%%]", accuracy)))

	footer := strings.Builder{}

	// Si terminó, mostramos el Top de letras más problemáticas
	if m.completed {
		if len(m.errorByLetter) == 0 {
			footer.WriteString(Style("correct").Render("Perfecto! Ningún error."))
		} else {
			footer.WriteString(Style("error").Bold(true).Render("Letras fallidas:") + "\n")
			keys := slices.Collect(maps.Keys(m.errorByLetter))
			slices.Sort(keys)
			// Mostrar las letras fallidas
			for _, letra := range keys {
				charDisplay := string(letra)
				if letra == ' ' {
					charDisplay = "Espacio"
				}
				fmt.Fprintf(
					&footer,
					"  > %s: %s\n",
					Style("incorrect").Bold(true).Render(charDisplay),
					Style("incorrect").Render(fmt.Sprintf("%d veces", m.errorByLetter[letra])),
				)
			}
		}

		footer.WriteString("\n" + Style("stats").Bold(true).Render("¡Prueba completada con éxito! Presiona ESC para salir.\n"))
	}

	return header + "\n\n" + textInput + "\n\n" + stats.String() + "\n\n" + footer.String() + "\n"
}
