package h

import (
	"flag"
	"fmt"
	"time"
)

var (
	partFlag   = flag.Int("p", 0, "nur Teil 1 oder 2 ausführen (0 = beide)")
	sampleFlag = flag.Bool("s", false, "sample.txt statt input.txt verwenden")
)

// Run führt part1 und part2 aus, misst die Zeit pro Teil und respektiert die Flags:
//
//	-p 1 / -p 2   nur einen Teil ausführen
//	-s            sample.txt statt input.txt lesen
//
// Ein Teil darf sein:
//   - func() any  → Run gibt das Ergebnis aus (neuer Stil, siehe templates/main.go)
//   - func()      → der Teil druckt selbst (alter Stil)
//   - nil         → wird übersprungen
func Run(part1, part2 any) {
	flag.Parse()
	for i, part := range []any{part1, part2} {
		n := i + 1
		if *partFlag != 0 && *partFlag != n {
			continue
		}
		start := time.Now()
		switch f := part.(type) {
		case nil:
			fmt.Printf("Part %d: –\n", n)
		case func() any:
			res := f()
			fmt.Printf("Part %d: %v  (%v)\n", n, res, since(start))
		case func():
			fmt.Printf("── Part %d ──\n", n)
			f()
			fmt.Printf("   (%v)\n", since(start))
		default:
			panic(fmt.Sprintf("h.Run: Part %d hat ungültigen Typ %T", n, part))
		}
	}
}

func since(t time.Time) time.Duration {
	return time.Since(t).Round(time.Microsecond)
}
