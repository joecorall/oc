// Command authority-search compares the local review queue with public
// datasets. It produces leads, never edits the catalogue or publishes links.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

func main() {
	cache := flag.String("cache", ".oc-cache/authority", "authority snapshots")
	index := flag.Bool("index-lc", false, "index gzip-compressed LC SKOS JSON-LD from stdin")
	fetch := flag.Bool("fetch", false, "download missing Wikidata snapshots")
	flag.Parse()
	var err error
	switch {
	case *index:
		var src *gzip.Reader
		src, err = gzip.NewReader(os.Stdin)
		if err == nil {
			err = indexLC(src, os.Stdout)
			src.Close()
		}
	case *fetch:
		err = download(*cache)
	default:
		err = search(*cache, os.Stdin, os.Stdout)
	}
	if err != nil {
		log.Fatal(err)
	}
}

var omit = map[string]bool{}

func init() {
	for _, word := range strings.Fields("of in the for on at and by with a st sts saint saints righteous holy venerable martyr martyrs priest monk hieromartyr bishop archbishop abbot metropolitan patriarch prince king confessor virgin blessed great new wonderworker apostle relics uncovering translation finding repose свети света св преподобни мученик мученица свештеномученик преподобна") {
		omit[word] = true
	}
}
func normalize(label string) string {
	words := strings.FieldsFunc(strings.ToLower(label), func(r rune) bool { return !unicode.IsLetter(r) })
	return strings.Join(slices.DeleteFunc(words, func(s string) bool { return omit[s] }), " ")
}

type record struct {
	uri, name, kind, wd, lc, wdReview, lcReview, lcHeading string
	wikidata, library                                      []string
}
type queue struct {
	rows    []*record
	terms   map[string][]*record
	numbers map[string]*record
}

var parenthetical = regexp.MustCompile(`\([^)]*\)`)

func readQueue(in io.Reader) (*queue, error) {
	q := &queue{terms: map[string][]*record{}, numbers: map[string]*record{}}
	ids := map[string]*record{}
	rd := csv.NewReader(bufio.NewReaderSize(in, 512<<10))
	header, err := rd.Read()
	if err != nil {
		return nil, err
	}
	cols := map[string]int{}
	for i, k := range header {
		cols[k] = i
	}
	for _, k := range strings.Fields("local_uri preferred_name kind wikidata name_authority heading wikidata_review lc_review lc_heading") {
		if _, ok := cols[k]; !ok {
			return nil, fmt.Errorf("missing %s column, rebuild authorities.csv", k)
		}
	}
	for {
		row, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		get := func(s string) string { return row[cols[s]] }
		uri := get("local_uri")
		rec := ids[uri]
		if rec == nil {
			rec = &record{uri: uri, name: get("preferred_name"), kind: get("kind"), wd: get("wikidata"), lc: get("name_authority"), wdReview: get("wikidata_review"), lcReview: get("lc_review"), lcHeading: get("lc_heading")}
			ids[uri] = rec
			q.rows = append(q.rows, rec)
			if rec.lc != "" {
				q.numbers[filepath.Base(rec.lc)] = rec
			}
		}
		if rec.kind == "rubric" {
			continue
		}
		for _, label := range []string{rec.name, get("heading")} {
			term := normalize(parenthetical.ReplaceAllString(label, ""))
			if term != "" && !slices.Contains(q.terms[term], rec) {
				q.terms[term] = append(q.terms[term], rec)
			}
		}
	}
	return q, nil
}

func (q *queue) wikidata(in io.Reader) error {
	type binding struct{ Value string }
	var doc struct {
		Results struct{ Bindings []map[string]binding }
	}
	if err := json.NewDecoder(in).Decode(&doc); err != nil {
		return err
	}
	if len(doc.Results.Bindings) == 0 {
		return fmt.Errorf("empty Wikidata results")
	}
	for _, row := range doc.Results.Bindings {
		id := filepath.Base(row["id"].Value)
		for _, lang := range []string{"en", "sr", "ru"} {
			label := row[lang].Value
			for _, r := range q.terms[normalize(label)] {
				candidate := id + " " + label + " (rev " + row["rev"].Value + ")"
				if r.wd == "" && !slices.Contains(r.wikidata, candidate) {
					r.wikidata = append(r.wikidata, candidate)
				}
			}
		}
	}
	return nil
}

func (q *queue) lcNames(in io.Reader) error {
	rd := csv.NewReader(bufio.NewReaderSize(in, 512<<10))
	rd.ReuseRecord = true
	header, err := rd.Read()
	if err != nil {
		return err
	}
	if !slices.Equal(header, []string{"lccn", "heading"}) {
		return fmt.Errorf("invalid LC index")
	}
	for {
		row, err := rd.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		id, label := row[0], row[1]
		if r := q.numbers[id]; r != nil {
			r.library = []string{id + " " + label}
		}
		term := normalize(label)
		// Avoid thousands of unrelated modern people with the same given name.
		if !strings.Contains(term, " ") && !strings.Contains(label, ", Saint") && !strings.Contains(label, ", Apostle") {
			continue
		}
		for _, r := range q.terms[term] {
			if r.lc == "" {
				r.library = append(r.library, id+" "+label)
			}
		}
	}
}

func result(link, review string, hits []string) string {
	if review != "" {
		return review
	}
	if link != "" {
		return "linked"
	}
	if len(hits) > 0 {
		return "candidates"
	}
	return "no candidate in snapshot"
}

func search(cache string, in io.Reader, out io.Writer) error {
	q, err := readQueue(in)
	if err != nil {
		return err
	}
	for i := range conditions {
		f, err := os.Open(filepath.Join(cache, fmt.Sprintf("saints-wd%d.json", i)))
		if err != nil {
			return err
		}
		err = q.wikidata(f)
		f.Close()
		if err != nil {
			return err
		}
	}
	f, err := os.Open(filepath.Join(cache, "names.csv"))
	if err != nil {
		return err
	}
	defer f.Close()
	if err = q.lcNames(f); err != nil {
		return err
	}
	w := csv.NewWriter(out)
	if err = w.Write(strings.Fields("local_uri preferred_name kind wikidata wikidata_status wikidata_candidates name_authority lc_status lc_headings")); err != nil {
		return err
	}
	for _, r := range q.rows {
		slices.Sort(r.wikidata)
		slices.Sort(r.library)
		wd, lc := result(r.wd, r.wdReview, r.wikidata), result(r.lc, r.lcReview, r.library)
		if r.kind == "rubric" {
			wd, lc = "not applicable", "not applicable"
		}
		if r.lcHeading != "" && len(r.library) > 0 && r.library[0] != filepath.Base(r.lc)+" "+r.lcHeading {
			lc = "changed heading"
		}
		if r.lc != "" && len(r.library) == 0 {
			if r.lcReview == "heading checked" {
				lc = "checked separately, absent from index"
			} else {
				lc = "check missing LC heading"
			}
		}
		if err = w.Write([]string{r.uri, r.name, r.kind, r.wd, wd, strings.Join(r.wikidata, " | "), r.lc, lc, strings.Join(r.library, " | ")}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
