package reader

import (
	"bufio"
	"bytes"
	"embed"
	_ "embed" // Importación necesaria para usar //go:embed
	"fmt"
	"math/rand"
	"regexp"
	"time"
)

type DicType string

const (
	DicSpa = "spa.dat"
	DicEng = "eng.dat"
)

//go:embed data/*.dat
var diccionarios embed.FS
var archivoDiccionario []byte

// Obtiene palabras aleatorias de uno de los diccionarios disponibles en `data/`
func GetWords(dic DicType, patronRegex string, n int) ([]string, error) {
	fmt.Printf("Obteniendo palabras aleatorias de %v...\n", dic)
	var err error
	archivoDiccionario, err = diccionarios.ReadFile(fmt.Sprintf("data/%s.dat", dic))
	lectorBytes := bytes.NewReader(archivoDiccionario)

	var re *regexp.Regexp
	if patronRegex != "" {
		re, err = regexp.Compile(patronRegex)
		if err != nil {
			return nil, fmt.Errorf("regex inválida: %w", err)
		}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	resultado := make([]string, 0, n)
	palabrasValidasContadas := 0

	scanner := bufio.NewScanner(lectorBytes)

	for scanner.Scan() {
		lineaBytes := scanner.Bytes()

		if re != nil && !re.Match(lineaBytes) {
			continue
		}

		palabrasValidasContadas++

		if len(resultado) < n {
			resultado = append(resultado, string(lineaBytes))
		} else {
			j := r.Intn(palabrasValidasContadas)
			if j < n {
				resultado[j] = string(lineaBytes)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return resultado, nil
}
