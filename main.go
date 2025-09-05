package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

var words = []string{
	"home", "row", "type", "quick", "brown", "fox", "jumps", "over", "lazy", "dog",
	"hello", "world", "keyboard", "practice", "random", "input", "output", "stream",
	"buffer", "golang", "package", "import", "function", "return", "variable",
	"constant", "array", "slice", "map", "channel", "select", "defer", "pointer",
	"struct", "method", "interface", "error", "context", "timer", "ticker",
	"read", "write", "line", "space", "shift", "enter", "escape", "arrow",
	"asdf", "jkl;", "qwer", "zxcv", "jump", "stretch", "index", "middle",
	"ring", "pinky", "thumb", "north", "south", "east", "west", "edge",
	"center", "repeat", "rhythm", "glyph", "swift", "crisp", "snack",
	"brick", "stack", "trace", "debug", "build", "run", "test",
	"focus", "speed", "accuracy", "steady", "smooth", "flow",
	"train", "habit", "muscle", "memory", "learn", "daily",
	"time", "track", "score", "result", "again",
}

func main() {
	src := rand.NewSource(time.Now().UnixMicro())
	rand.New(src)

	numRounds := 20
	pickPerRound := 5

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Typing practice")
	fmt.Println("Press Enter to start...")

	_, _ = reader.ReadString('\n')

	total := 0
	correct := 0
	startAll := time.Now()

	for round := 1; round <= numRounds; round++ {
		selection := pickRandomWords(words, pickPerRound)
		target := strings.Join(selection, " ")
		fmt.Printf("\nRound %d/%d\n", round, numRounds)
		fmt.Println(target)
		fmt.Print("> ")

		roundStart := time.Now()

		line, _ := reader.ReadString('\n')
		elapsed := time.Since(roundStart)

		line = strings.TrimSpace(line)
		total++

		if line == target {
			correct++
			fmt.Printf("✓ Correct (%0.2fs)\n", elapsed.Seconds())
		} else {
			fmt.Printf("✗ Mismatch (%0.2fs)\n", elapsed.Seconds())
			showDiff(target, line)
		}
	}

	totalElapsed := time.Since(startAll).Seconds()
	fmt.Printf("\nDone! Score: %d/%d, Accuracy: %0.1f%%, Time: %0.1fs\n",
		correct, total, 100*float64(correct)/float64(total), totalElapsed)
}

func pickRandomWords(pool []string, n int) []string {
	if n >= len(pool) {
		n = len(pool)
	}
	indecies := rand.Perm(len(pool))[:n]
	out := make([]string, n)
	for i, idx := range indecies {
		out[i] = pool[idx]
	}
	return out
}

func showDiff(expected, got string) {
	max := len(expected)
	if len(got) > max {
		max = len(got)
	}
	var b strings.Builder
	b.WriteString("Expected: ")
	b.WriteString(expected)
	b.WriteString("\nGot: ")
	b.WriteString(got)
	b.WriteString("\nDiff: ")

	for i := 0; i < max; i++ {
		var e, g byte
		if i < len(expected) {
			e = expected[i]
		}
		if i < len(got) {
			g = got[i]
		}
		if e == g {
			b.WriteByte(' ')
		} else {
			b.WriteByte('^')
		}
	}
	fmt.Println(b.String())
}
