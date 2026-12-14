package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// LC publishes one SKOS JSON-LD graph per line. Extract the preferred headings
// once, so successive reviews can scan a small index without expanding the dump.
func indexLC(src io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(src)
	sc.Buffer(make([]byte, 64<<10), 128<<20)
	wr := csv.NewWriter(out)
	if err := wr.Write([]string{"lccn", "heading"}); err != nil {
		return err
	}
	count, skipped := 0, 0
	for sc.Scan() {
		line := sc.Bytes()
		if !bytes.Contains(line, []byte(`"skos:prefLabel"`)) {
			skipped++
			continue
		}
		id, label, err := lcHeading(line)
		if err != nil {
			return fmt.Errorf("LC record %d: %w", count+skipped+1, err)
		}
		if err := wr.Write([]string{id, label}); err != nil {
			return err
		}
		count++
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if skipped > 0 {
		fmt.Fprintf(os.Stderr, "Skipped %d records without a preferred label\n", skipped)
	}
	if count == 0 {
		return fmt.Errorf("empty LC dump")
	}
	wr.Flush()
	return wr.Error()
}

func lcHeading(line []byte) (string, string, error) {
	// Skip alternate labels and change history. Decode escapes with encoding/json.
	var fields [2]string
	for i, field := range []string{`"@id"`, `"skos:prefLabel"`} {
		pos := bytes.Index(line, []byte(field))
		if pos < 0 {
			return "", "", fmt.Errorf("missing %s", field)
		}
		rest := bytes.TrimSpace(line[pos+len(field):])
		if len(rest) == 0 || rest[0] != ':' {
			return "", "", fmt.Errorf("invalid %s", field)
		}
		rest = bytes.TrimSpace(rest[1:])
		if len(rest) > 0 && rest[0] == '"' {
			end := bytes.IndexByte(rest[1:], '"')
			if end >= 0 && !bytes.ContainsRune(rest[1:end+1], '\\') {
				fields[i] = string(rest[1 : end+1])
				continue
			}
		}
		var v any
		if err := json.NewDecoder(bytes.NewReader(rest)).Decode(&v); err != nil {
			return "", "", err
		}
		if list, ok := v.([]any); ok && len(list) > 0 {
			v = list[0]
		}
		switch x := v.(type) {
		case string:
			fields[i] = x
		case map[string]any:
			fields[i], _ = x["@value"].(string)
		}
	}
	_, id, ok := strings.Cut(fields[0], "/authorities/names/")
	if !ok || id == "" || fields[1] == "" {
		return "", "", fmt.Errorf("unexpected LC heading %q", fields)
	}
	return id, fields[1], nil
}
