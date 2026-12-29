package acceptinterfacesreturnstructs

import (
	"bufio"
	"io"
	"strings"
)

type Stats struct{ Lines, Words int }

func Analyze(r io.Reader) (Stats, error) {
	var stats Stats
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		stats.Lines++
		stats.Words += len(strings.Fields(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return Stats{}, err
	}
	return stats, nil
}
