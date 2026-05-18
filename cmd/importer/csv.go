package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

type csvRow struct {
	ExternalID  string
	Title       string
	Description string
	Filename    string // exact file name of the image in the photos directory
}

func parseCSV(r io.Reader) ([]csvRow, error) {
	cr := csv.NewReader(r)
	headers, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read headers: %w", err)
	}

	idx := make(map[string]int, len(headers))
	for i, h := range headers {
		idx[strings.TrimSpace(strings.ToLower(h))] = i
	}

	for _, col := range []string{"id", "title", "description", "filename"} {
		if _, ok := idx[col]; !ok {
			return nil, fmt.Errorf("missing required column: %q", col)
		}
	}

	var rows []csvRow
	for {
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}
		rows = append(rows, csvRow{
			ExternalID:  strings.TrimSpace(record[idx["id"]]),
			Title:       strings.TrimSpace(record[idx["title"]]),
			Description: strings.TrimSpace(record[idx["description"]]),
			Filename:    strings.TrimSpace(record[idx["filename"]]),
		})
	}
	return rows, nil
}
