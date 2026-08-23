package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const VERSION = "v2.0.0"

type ErrorEntry struct {
	File    string
	Line    int
	Type    string
	Message string
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	fmt.Println("========================================")
	fmt.Printf("  AI-Error-Parser %s\n", VERSION)
	fmt.Println("  Parse and analyze error logs")
	fmt.Println("========================================")
	fmt.Println()

	if info, _ := os.Stat(path); info != nil && !info.IsDir() {
		parseLogFile(path)
	} else {
		fmt.Printf("Scanning %s for error files...\n\n", path)
		os.Chdir(path)
		entries, _ := os.ReadDir(".")
		for _, e := range entries {
			name := e.Name()
			if strings.HasSuffix(name, ".log") || strings.HasSuffix(name, ".err") {
				fmt.Printf("--- %s ---\n", name)
				parseLogFile(name)
			}
		}
	}
}

func parseLogFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("Cannot open: %v\n", err)
		return
	}
	defer file.Close()

	errorPattern := regexp.MustCompile(`(?i)(error|fatal|panic|exception|fail)`)
	lineNum := 0
	var errors []ErrorEntry

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if errorPattern.MatchString(line) {
			etype := "ERROR"
			if strings.Contains(strings.ToUpper(line), "FATAL") {
				etype = "FATAL"
			} else if strings.Contains(strings.ToUpper(line), "PANIC") {
				etype = "PANIC"
			}
			errors = append(errors, ErrorEntry{path, lineNum, etype, strings.TrimSpace(line)})
		}
	}

	if len(errors) == 0 {
		fmt.Println("  No errors found")
	} else {
		fmt.Printf("  Found %d errors:\n", len(errors))
		for _, e := range errors {
			fmt.Printf("    [%s] line %d: %s\n", e.Type, e.Line, truncate(e.Message, 100))
		}
	}
	fmt.Println()
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
