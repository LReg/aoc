package h

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// inputPath sucht input.txt (bzw. sample.txt bei -s) erst im aktuellen
// Arbeitsverzeichnis, dann im Quellordner des aufrufenden main-Packages.
// So funktioniert auch "go run ./2024/day21" vom Repo-Root aus.
func inputPath() string {
	name := "input.txt"
	if *sampleFlag {
		name = "sample.txt"
	}
	if _, err := os.Stat(name); err == nil {
		return name
	}
	pcs := make([]uintptr, 32)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		fr, more := frames.Next()
		if strings.HasPrefix(fr.Function, "main.") {
			return filepath.Join(filepath.Dir(fr.File), name)
		}
		if !more {
			return name
		}
	}
}

func GetLinesAsSlice() []string {
	file, err := os.Open(inputPath())
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	slice := make([]string, 0, 50)
	for scanner.Scan() {
		slice = append(slice, scanner.Text())
	}
	return slice
}

func GetLinesAsRuneSlices() [][]rune {
	lines := GetLinesAsSlice()
	lr := make([][]rune, 0)
	for _, l := range lines {
		ra := []rune(l)
		lr = append(lr, ra)
	}
	return lr
}

func GetLinesAsOneRuneSlice() []rune {
	lines := GetLinesAsSlice()
	arr := make([]rune, 0)
	for _, l := range lines {
		arr = append(arr, []rune(l)...)
	}
	strings.Ru
	return arr
}

func GetLinesAsOneString() string {
	lines := GetLinesAsSlice()
	return strings.Join(lines, "")
}

func PrintGrid(grid [][]byte) {
	// zeile
	for y, _ := range Iter(len(grid[0])) {
		//spalte
		for x, _ := range Iter(len(grid)) {
			fmt.Printf("%c", grid[x][y])
		}
		fmt.Printf("\n")
	}
}
