package main

import (
	"fmt"
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joecorall/oc/internal/eastern"
	"github.com/joecorall/oc/internal/snapshot"
)

var number = regexp.MustCompile(`<strong>\s*(\d+)\s*</strong>`)
var tags = regexp.MustCompile("<[^>]*>")

var lineBreak = regexp.MustCompile(`(?i)<br\s*/?>`)

// Earlier monthly imports flattened line breaks. Only restore boundaries
// between known observances. "St. Xenia of St. Petersburg" is a single name.
var flattenedHeadline = regexp.MustCompile(`^(Circumcision of the Lord|Apostle Philip|St[.] Barbara|Mid-Pentecost|Leave-taking of Pascha|ASCENSION OF THE LORD|3rd Day of the Holy Trinity) ((?:St[.]|Ss[.]|Great-Martyr) .+)$`)

func normalizedHeadline(text string) string {
	return flattenedHeadline.ReplaceAllString(text, "$1; $2")
}

func field(cell, name string) (*string, error) {
	_, rest, ok := strings.Cut(cell, `<div class="cal_day_`+name)
	raw, _, end := strings.Cut(rest, "</div>")
	if !ok || !end {
		return nil, fmt.Errorf("missing %s", name)
	}
	parts := []string{"<div" + raw}
	if name == "feast" {
		parts = lineBreak.Split(parts[0], -1)
	}
	var lines []string
	for _, part := range parts {
		text := html.UnescapeString(tags.ReplaceAllString(part, " "))
		line := strings.Join(strings.Fields(text), " ")
		if name == "feast" {
			line = strings.Trim(line, " ;")
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	v := strings.Join(lines, "; ")
	if name == "feast" {
		v = normalizedHeadline(v)
	}
	if v == "" {
		return nil, nil
	}
	if !utf8.ValidString(v) {
		return nil, fmt.Errorf("unexpected encoding in %s", name)
	}
	return &v, nil
}
func parseMonth(page string, t time.Time, out map[string]Entry) error {
	if !strings.Contains(page, strings.ToUpper(t.Format("January 2006"))) {
		return fmt.Errorf("unexpected month %v", t)
	}
	n := 0
	for _, cell := range strings.Split(page, `<td class="sm_month_day"`)[1:] {
		header, _, _ := strings.Cut(cell, "<style>")
		m := number.FindStringSubmatch(header)
		if m == nil {
			continue
		}
		day, _ := strconv.Atoi(m[1])
		n++
		if day != n {
			return fmt.Errorf("unexpected day %d in %v", day, t)
		}
		h, e := field(cell, "feast")
		if e != nil {
			return e
		}
		f, e := field(cell, "fast")
		if e != nil {
			return e
		}
		out[t.AddDate(0, 0, n-1).Format(time.DateOnly)] = Entry{h, f}
	}
	if n != t.AddDate(0, 1, -1).Day() {
		return fmt.Errorf("incomplete month %v", t)
	}
	return nil
}
func refreshYear(p Profile, y int, path string) error {

	out := map[string]Entry{}
	for t := jan(y); t.Year() == y; t = t.AddDate(0, 1, 0) {
		url := t.Format(p.Calendar)
		var page []byte
		if os.Getenv("CACHE") != "" {
			var err error
			page, err = fetch(url, t.Format("01"))
			if err != nil {
				return err
			}
		} else {
			route, ok := strings.CutPrefix(url, "https://www.easterndiocese.org/calendar/")
			if !ok {
				return fmt.Errorf("no reviewed monthly importer for %s", url)
			}
			page = eastern.Download("/calendar/" + route)
		}
		if e := parseMonth(string(page), t, out); e != nil {
			return e
		}
	}
	return snapshot.JSON(path, out)
}
