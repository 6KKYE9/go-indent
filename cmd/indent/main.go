package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"indent"
)

func main() {
	prefix := "  "
	nonBlank := false
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-prefix":
			if i+1 < len(args) {
				prefix = args[i+1]
				i++
			}
		case "-nonblank":
			nonBlank = true
		}
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var sb strings.Builder
	for sc.Scan() {
		sb.WriteString(sc.Text())
		sb.WriteString("\n")
	}
	if nonBlank {
		fmt.Print(indent.IndentNonBlank(sb.String(), prefix))
	} else {
		fmt.Print(indent.Indent(sb.String(), prefix))
	}
}
