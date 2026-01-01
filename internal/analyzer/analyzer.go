package analyzer

import (
	"bufio"
	"io"
	"strings"
)

// CountByLevel counts log lines that contain a given level (e.g. ERROR)
func CountByLevel(r io.Reader, level string) (int, error) {
	scanner := bufio.NewScanner(r)
	count := 0

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, level) {
			count++
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return count, nil
}
