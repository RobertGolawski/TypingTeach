# Typing Trainer (Go CLI)

A simple command-line typing practice tool written in Go. I built this while getting used to a new keyboard so I’d have a lightweight, offline way to practice. Yes, I know plenty of online typing tests exist, but I wanted something minimal, hackable, and runnable right from my terminal.

## Features
- Curated word list designed for warmups, common patterns, and finger stretches
- Randomized prompts per round
- Line-based input with correctness check and simple diff
- Time tracking per round and overall session
- Summary with score and accuracy

## How it works
- The program picks a small set of words at random for each round and prints them.
- You type the line exactly and press Enter.
- It reports whether you matched, how long it took, and shows a simple character diff on mistakes.
- After all rounds, it shows your accuracy and total time.

## Quick start

Prerequisites:
- Go 1.20+ installed

Build and run:
```bash
go run .
# or
go build -o typing-trainer
./typing-trainer
```

You’ll see:
- A start prompt (press Enter to begin)
- A series of rounds with randomized word sequences
- A final score summary

## Configuration

Open `main.go` and adjust:
- `numRounds`: number of rounds in a session (default: 20)
- `pickPerRound`: how many words per round (default: 5)
- `words`: the word pool; add or remove words to fit your goals

Example focused drills:
- Speed bursts: set `pickPerRound = 1`, `numRounds = 100`
- Endurance lines: set `pickPerRound = 10–15`, `numRounds = 10`
- Home-row only: replace `words` with home-row patterns

## Awaiting user input (CLI)

This tool uses a buffered reader to block until Enter:
```go
reader := bufio.NewReader(os.Stdin)
_, _ = reader.ReadString('\n') // waits for Enter
line, _ := reader.ReadString('\n') // reads a line per round
```

## Sample code (core loop)

```go
reader := bufio.NewReader(os.Stdin)
fmt.Println("Typing Practice")
fmt.Println("Press Enter to start...")
_, _ = reader.ReadString('\n')

for round := 1; round <= numRounds; round++ {
    selection := pickRandomWords(words, pickPerRound)
    target := strings.Join(selection, " ")
    fmt.Printf("\nRound %d/%d\n", round, numRounds)
    fmt.Println(target)
    fmt.Print("> ")

    roundStart := time.Now()
    input, _ := reader.ReadString('\n')
    elapsed := time.Since(roundStart)

    input = strings.TrimSpace(input)
    if input == target {
        fmt.Printf("✓ Correct (%0.2fs)\n", elapsed.Seconds())
    } else {
        fmt.Printf("✗ Mismatch (%0.2fs)\n", elapsed.Seconds())
        showDiff(target, input)
    }
}
```

## Why I built this

I switched to a new keyboard and wanted something I could:
- Run locally without a browser
- Tweak easily (word lists, rounds, timing)
- Extend over time (WPM, per-character stats, custom drills)

It’s intentionally simple so I can iterate quickly as my muscle memory improves.

## Possible improvements

- WPM and CPM metrics
- Per-character accuracy and error heatmaps
- Adjustable difficulty tiers (home row, punctuation, programming symbols)
- Endless mode until Ctrl+C
- JSON/CSV export of session stats
- Colorized output and better diffing
