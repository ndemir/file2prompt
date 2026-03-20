package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func isBinary(data []byte) bool {
	checkLen := len(data)
	if checkLen > 512 {
		checkLen = 512
	}
	for i := 0; i < checkLen; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}

func copyToClipboard(text string) error {
	cmd := exec.Command("xclip", "-selection", "clipboard")
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w\nMake sure xclip is installed: sudo apt install xclip", err)
	}
	return nil
}

func main() {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		fmt.Fprintln(os.Stderr, "Usage: find <dir> | file2prompt")
		os.Exit(1)
	}

	var builder strings.Builder
	scanner := bufio.NewScanner(os.Stdin)
	fileCount := 0

	for scanner.Scan() {
		path := strings.TrimSpace(scanner.Text())
		if path == "" {
			continue
		}

		info, err := os.Stat(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot stat %s: %v\n", path, err)
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}

		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot read %s: %v\n", path, err)
			continue
		}

		if isBinary(data) {
			continue
		}

		if fileCount > 0 {
			builder.WriteString("\n\n---\n\n")
		}
		builder.WriteString("<file>\n<file_path>")
		builder.WriteString(path)
		builder.WriteString("</file_path>\n<file_content>\n")
		builder.Write(data)
		builder.WriteString("\n</file_content>\n</file>")
		fileCount++
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
		os.Exit(1)
	}

	if fileCount == 0 {
		fmt.Fprintln(os.Stderr, "no files to process")
		os.Exit(1)
	}

	output := builder.String()

	if err := copyToClipboard(output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Copied %d file(s) to clipboard.\n", fileCount)
}
