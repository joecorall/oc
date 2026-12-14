package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/joecorall/oc/internal/snapshot"
)

// The edition directory and book filename supply the other two coordinates.
// Keep one verse per line so that changing a reading produces a local diff.
type verseRow struct {
	Chapter int     `json:"chapter"`
	Verse   int     `json:"verse"`
	Text    *string `json:"text"`
}

func editionBooks(id string) []string {
	if id != "eng-lxx2012" {
		return ntBooks
	}
	var books []string
	for _, code := range codes {
		if !slices.Contains(ntBooks, code) {
			books = append(books, code)
		}
	}
	slices.Sort(books)
	return books
}

func readEdition(id string) (bible, error) {
	result := bible{}
	for _, book := range editionBooks(id) {
		path := filepath.Join("data/bible", id, book+".jsonl")
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		chapters, err := decodeBook(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		result[book] = chapters
	}
	return result, nil
}

func decodeBook(data []byte) (map[int]map[int]string, error) {
	chapters := map[int]map[int]string{}
	scan := bufio.NewScanner(bytes.NewReader(data))
	var line, chapter, verse int
	for scan.Scan() {
		line++
		var row verseRow
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		// Some editions skip verse numbers. Do not fill the gaps.
		if row.Chapter < 1 || row.Verse < 1 || row.Text == nil {
			return nil, fmt.Errorf("line %d: invalid verse", line)
		}
		if row.Chapter < chapter || row.Chapter == chapter && row.Verse <= verse {
			return nil, fmt.Errorf("line %d: duplicate or out-of-order verse %d:%d", line, row.Chapter, row.Verse)
		}
		if row.Chapter != chapter {
			chapters[row.Chapter] = map[int]string{}
		}
		chapter, verse = row.Chapter, row.Verse
		chapters[chapter][verse] = *row.Text
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	if line == 0 {
		return nil, fmt.Errorf("empty book")
	}
	return chapters, nil
}

func encodeBook(chapters map[int]map[int]string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	for _, chapter := range sortedNumbers(chapters) {
		for _, verse := range sortedNumbers(chapters[chapter]) {
			text := chapters[chapter][verse]
			if err := enc.Encode(verseRow{chapter, verse, &text}); err != nil {
				return nil, err
			}
		}
	}
	return buf.Bytes(), nil
}

func sortedNumbers[V any](m map[int]V) []int {
	n := make([]int, 0, len(m))
	for k := range m {
		n = append(n, k)
	}
	slices.Sort(n)
	return n
}

func writeEdition(id string, b bible) error {
	books := editionBooks(id)
	if len(books) != len(b) {
		return fmt.Errorf("%s: expected %d books, found %d", id, len(books), len(b))
	}
	for _, code := range books {
		if len(b[code]) == 0 {
			return fmt.Errorf("%s: missing book %s", id, code)
		}
	}
	for _, code := range books {
		data, err := encodeBook(b[code])
		if err != nil {
			return err
		}
		if err := snapshot.Write(filepath.Join("data/bible", id, code+".jsonl"), data); err != nil {
			return err
		}
	}
	return nil
}
