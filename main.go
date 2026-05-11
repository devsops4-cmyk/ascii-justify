package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	var align string
	var args []string

	startIndex := 1

	// Check if first argument is a valid flag
	if len(os.Args) > 1 {
		firstArg := os.Args[1]

		// Handle all three cases for first argument
		if smart, abdul := strings.CutPrefix(firstArg, "--align="); abdul {

			value := smart

			if value != "" {
				// Valid flag with value
				align = value
				startIndex = 2
			} else {
				// Empty value: "--align=" treated as text
				args = append(args, firstArg)
				startIndex = 2
			}
		} else if firstArg == "--align" {
			// "--align" treated as text
			args = append(args, firstArg)
			startIndex = 2
		}

	}

	// Collect remaining arguments
	for i := startIndex; i < len(os.Args); i++ {
		arg := os.Args[i]

		// Check if user put flag in wrong position
		if ok, found := strings.CutPrefix(arg, "--align="); found {
			value := ok

			// Only error if it's a valid flag (has value)
			if value != "" {
				fmt.Println("Error: --align flag must be the first argument")
				usage()
				return
			}
		} else if arg == "--align" {
			// Only error if it's NOT the first argument
			fmt.Println("Error: --align flag must be the first argument")
			usage()
			return
		}

		args = append(args, arg)
	}

	// Must have at least TEXT
	if len(args) == 0 {
		usage()
		return
	}

	//  Maximum 2 arguments (TEXT + BANNER)
	if len(args) > 2 {
		usage()
		return
	}

	// Alignment value (if provided)
	if align != "" {
		validAligns := []string{"left", "right", "center", "justify"}
		isValid := false
		for _, v := range validAligns {
			if align == v {
				isValid = true
				break
			}
		}
		if !isValid {
			fmt.Printf("Error: Invalid alignment '%s'\n", align)
			fmt.Printf("Valid options: %s\n", strings.Join(validAligns, ", "))
			return
		}
	}

	// EXTRACT: TEXT required
	input := args[0]

	if strings.TrimSpace(input) == "" {
		fmt.Println("Error: TEXT cannot be empty")
		return
	}

	//  BANNER (optional, default to standard.txt)
	bannerFile := "standard.txt"
	if len(args) == 2 {
		bannerFile = args[1]
		if !strings.HasSuffix(bannerFile, ".txt") {
			bannerFile += ".txt"
		}
	}

	// READ BANNER FILE
	data, err := os.ReadFile(bannerFile)
	if err != nil {
		log.Printf("File read error: %v", err)
		fmt.Println("Available banners: standard.txt, shadow.txt, thinkertoy.txt")
		return
	}

	banner := string(data)
	banner = strings.ReplaceAll(banner, "\r", "")
	bannerTwo := strings.Split(banner, "\n")
	line := strings.Split(input, "\\n")

	terminalWidth := getTerminalWidth()

	// RENDER
	var output string
	for i, word := range line {
		if word == "" && i == 0 {
			continue
		}
		if word == "" {
			output += "\n"
			continue
		}

		// Validate characters
		for _, ascii := range word {
			if ascii < 32 || ascii > 126 {
				fmt.Println("ASCII PRINTED CHARACTER OUT OF RANGE")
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

func renderJustified(text string, bannerTwo []string, terminalWidth int) string {
	words := strings.Fields(text)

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

	var result strings.Builder
	for row := range 8 {
		totalWordWidth := 0
		for w := range words {
			totalWordWidth += len(wordRows[w][row])
		}

		remainingSpace := terminalWidth - totalWordWidth
		gapCount := len(words) - 1

		if remainingSpace <= 0 {
			for w := range words {
				result.WriteString(wordRows[w][row])
			}
			result.WriteString("\n")
			continue
		}

		spacePerGap := remainingSpace / gapCount
		extraSpaces := remainingSpace % gapCount

		for w := range words {
			result.WriteString(wordRows[w][row])
			if w < len(words)-1 {
				spaces := spacePerGap
				if w < extraSpaces {
					spaces++
				}
				result.WriteString(strings.Repeat(" ", spaces))
			}
		}
		result.WriteString("\n")
	}

	return result.String()
}

func alignLine(line, align string, terminalWidth int) string {
	lineWidth := len(line)
	spacesNeeded := terminalWidth - lineWidth

	if spacesNeeded <= 0 || align == "" {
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

func usage() {
	fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
	fmt.Println()
	fmt.Println("Example: go run . --align=right something standard")
}
