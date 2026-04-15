package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	var align string

	flag.StringVar(&align, "align", "", "align the output (left, center, right, justify)")
	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER] \n\nEX: go run . --align=center something standard")
		return
	}

	// Check if user typed "--align left" (without =) by checking os.Args
	if !strings.HasPrefix(os.Args[1], "--align=") && os.Args[1]!=args[0]{
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER] \n\nEX: go run . --align=center something standard")
		return
	}

	bannerFile := "standard.txt"
	input := args[0]

	if len(args) == 2 {
		bannerFile = args[1]
		if !strings.HasSuffix(bannerFile, ".txt") {
			bannerFile += ".txt"
		}
	}

	data, err := os.ReadFile(bannerFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	banner := string(data)
	banner = strings.ReplaceAll(banner, "\r", "")
	bannerTwo := strings.Split(banner, "\n")
	line := strings.Split(input, "\\n")

	terminalWidth := getTerminalWidth()

	var output string
	for i, word := range line {
		if word == "" && i == 0 {
			continue
		}
		if word == "" {
			output += "\n"
			continue
		}

		// Validate characters first
		for _, ascii := range word {
			if ascii < 32 || ascii > 126 {
				fmt.Println("user input out of range")
				return
			}
		}

		if align == "justify" {
			output += renderJustified(word, bannerTwo, terminalWidth)
		} else {
			for row := 1; row < 9; row++ {
				var rowStr string
				for _, ascii := range word {
					start := (int(ascii) - 32) * 9
					rowStr += bannerTwo[start+row]
				}
				rowStr = alignLine(rowStr, align, terminalWidth)
				output += rowStr + "\n"
			}
		}
	}

	fmt.Print(output)
}

// renderJustified splits the text into words, renders each word separately,
// then distributes the remaining space evenly between the words
func renderJustified(text string, bannerTwo []string, terminalWidth int) string {
	words := strings.Fields(text)

	// Single word can't be justified, just return it
	if len(words) <= 1 {
		var result string
		for row := 1; row < 9; row++ {
			for _, ascii := range text {
				start := (int(ascii) - 32) * 9
				result += bannerTwo[start+row]
			}
			result += "\n"
		}
		return result
	}

	// Render each word into 8 rows of ASCII art
	wordRows := make([][]string, len(words))
	for w, word := range words {
		wordRows[w] = make([]string, 8)
		for row := 0; row < 8; row++ {
			for _, ascii := range word {
				start := (int(ascii) - 32) * 9
				wordRows[w][row] += bannerTwo[start+row+1]
			}
		}
	}

	// Build each row with distributed spacing
	var result string
	for row := 0; row < 8; row++ {
		// Calculate total width of all words for this row
		totalWordWidth := 0
		for w := range words {
			totalWordWidth += len(wordRows[w][row])
		}

		remainingSpace := terminalWidth - totalWordWidth
		gapCount := len(words) - 1

		// If line is too long, just concatenate without extra spaces
		if remainingSpace <= 0 {
			for w := range words {
				result += wordRows[w][row]
			}
			result += "\n"
			continue
		}

		// Distribute spaces evenly between words
		spacePerGap := remainingSpace / gapCount
		extraSpaces := remainingSpace % gapCount

		for w := range words {
			result += wordRows[w][row]
			if w < len(words)-1 {
				spaces := spacePerGap
				if w < extraSpaces {
					spaces++
				}
				result += strings.Repeat(" ", spaces)
			}
		}
		result += "\n"
	}

	return result
}

// alignLine pads a single line for left, center, or right alignment
func alignLine(line, align string, terminalWidth int) string {
	lineWidth := len(line)
	spacesNeeded := terminalWidth - lineWidth

	if spacesNeeded <= 0 || align == "" || align == "left" {
		return line
	}

	switch align {
	case "center":
		return strings.Repeat(" ", spacesNeeded/2) + line
	case "right":
		return strings.Repeat(" ", spacesNeeded) + line
	}
	return line
}

// getTerminalWidth gets actual terminal width using tput
func getTerminalWidth() int {
	cmd := exec.Command("tput", "cols")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 80
	}
	width, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 80
	}
	return width
}
