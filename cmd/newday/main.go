// newday legt einen neuen AoC-Tag aus templates/main.go an.
//
//	go run ./cmd/newday            fragt Jahr und Tag ab (Enter = heute)
//	go run ./cmd/newday 24 21      ohne Rückfrage (Jahr zwei- oder vierstellig)
//
// Muss im Repo-Root ausgeführt werden.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func main() {
	now := time.Now()
	year, day := now.Year(), now.Day()

	if len(os.Args) == 3 {
		year = mustAtoi(os.Args[1])
		day = mustAtoi(os.Args[2])
	} else {
		in := bufio.NewReader(os.Stdin)
		year = ask(in, "Jahr", year%100)
		day = ask(in, "Tag", day)
	}
	if year < 100 { // "26" → 2026
		year += 2000
	}
	if day < 1 || day > 25 {
		fail("Tag muss zwischen 1 und 25 liegen, nicht %d", day)
	}

	dir := filepath.Join(strconv.Itoa(year), fmt.Sprintf("day%d", day))
	mainFile := filepath.Join(dir, "main.go")
	if _, err := os.Stat(mainFile); err == nil {
		fail("%s existiert schon – nichts geändert", mainFile)
	}

	tmpl, err := os.ReadFile(filepath.Join("templates", "main.go"))
	if err != nil {
		fail("Template nicht gefunden (im Repo-Root ausführen?): %v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(mainFile, tmpl, 0o644); err != nil {
		fail("%v", err)
	}
	// Leere Input-Dateien anlegen (sind per .gitignore ausgeschlossen).
	for _, name := range []string{"input.txt", "sample.txt"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			_ = os.WriteFile(p, nil, 0o644)
		}
	}

	fmt.Printf("Angelegt: %s (+ input.txt, sample.txt)\n", mainFile)
	fmt.Printf("Puzzle:   https://adventofcode.com/%d/day/%d\n", year, day)
}

func ask(in *bufio.Reader, label string, def int) int {
	fmt.Printf("%s [%d]: ", label, def)
	line, _ := in.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return mustAtoi(line)
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		fail("keine Zahl: %q", s)
	}
	return n
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "Fehler: "+format+"\n", args...)
	os.Exit(1)
}
