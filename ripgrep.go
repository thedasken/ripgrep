package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	caseSensitive := true
	pattern := ""
	fileName := ""

	if len(os.Args) < 3 {
		fmt.Println("erreur: veuillez entrer un pattern et le nom du fichier à analyser")
		return
	}

	if os.Args[1] == "-i" {
		if len(os.Args) < 4 {
			fmt.Println("erreur: veuillez renseigner un pattern et le nom du fichier à analyser")
			return
		}

		caseSensitive = false
		pattern = os.Args[2]
		fileName = os.Args[3]
	} else {
		pattern = os.Args[1]
		fileName = os.Args[2]
	}

	err := searchFile(pattern, fileName, caseSensitive)
	if err != nil {
		fmt.Println("erreur:", err)
		return
	}
}

func searchFile(pattern string, fileName string, caseSensitive bool) error {
	lineNumber := 0
	found := false

	file, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		lineToSearch := line
		patternToSearch := pattern

		if !caseSensitive {
			lineToSearch = strings.ToLower(line)
			patternToSearch = strings.ToLower(pattern)
		}

		if strings.Contains(lineToSearch, patternToSearch) {
			fmt.Printf("%d: %s\n", lineNumber, line)
			found = true
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	if !found {
		fmt.Printf("aucune ligne ne contient: '%s'\n", pattern)
	}

	return nil
}
