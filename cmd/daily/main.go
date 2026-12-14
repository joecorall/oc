// Fetch only the public Eastern America daily commemorations, citations and fasting exceptions.
// No navigation to biography links, artwork, hymns or scripture.
package main

import (
	"flag"
	"fmt"
	"html"
	"log"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joecorall/oc/internal/eastern"
)

// A synaxis can list dozens of saints in one heading (2,339 bytes on
// 2027-10-11). Keep the whole line together with its source citations.
const maxHeadingBytes = 16 << 10

var tags = regexp.MustCompile("<[^>]*>")
var br = regexp.MustCompile("(?i)<br */?>")

var lifeRef = regexp.MustCompile(`(?i)<a(?:\s+[^>]*?)?\shref\s*=\s*["']https?://(?:www[.])?holytrinityorthodox[.]com/calendar/los/([a-z0-9_-]+/[a-z0-9_-]+[.]html?)["']`)

var readingRef = regexp.MustCompile(`(?is)<a [^>]*?/calendar/(reading[^"']+)["'][^>]*>(.*?)</a>`)

func plain(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, ""))), " ")
}
func parse(t time.Time, raw []byte) (*eastern.Day, error) {
	page := string(raw)
	if !utf8.Valid(raw) {
		var b strings.Builder
		for _, c := range raw {
			if c >= 128 && c <= 159 {
				b.WriteRune([]rune("€�‚ƒ„…†‡ˆ‰Š‹Œ�Ž��‘’“”•–—˜™š›œ�žŸ")[c-128])
			} else {
				b.WriteRune(rune(c))
			}
		}
		page = b.String()
	}
	h, s, ok := strings.Cut(page, `<span class="normaltext">`)
	date := t.Format("Monday January 2, 2006") + " / " + t.AddDate(0, 0, -13).Format("January 2, 2006")
	if !ok || !strings.Contains(h, date) || !strings.Contains(s, "jcal_img/") {
		return nil, fmt.Errorf("unexpected daily calendar or date, wanted %s", date)
	}
	s, readings, ok := strings.Cut(s, `<p class="pscriptureheader">`)
	if !ok {
		return nil, fmt.Errorf("missing scripture section on %s", date)
	}
	// The full calendar format can include additional liturgical sections.
	s, _, _ = strings.Cut(s, `<p class="`)
	_, readings, _ = strings.Cut(readings, `<span class="normaltext">`)
	readings, _, _ = strings.Cut(readings, `<p class="`)
	day := &eastern.Day{Lives: map[string][]string{}}
	// Keep the dated exceptions that add detail to the monthly fast.
	if _, header, found := strings.Cut(h, `<span class="headerfast">`); found {
		if text, _, closed := strings.Cut(header, "</span>"); closed {
			note := plain(text)
			if strings.HasSuffix(note, "Full abstention from food") || strings.HasSuffix(note, "Caviar Allowed") {
				day.FastException = note
			}
		}
	}
	for _, line := range br.Split(readings, -1) {
		matches := readingRef.FindAllStringSubmatch(line, -1)
		service := plain(readingRef.ReplaceAllString(line, ""))
		if len(matches) == 0 && service != "" {
			day.Readings = append(day.Readings, eastern.Reading{Reference: service})
		}
		for _, m := range matches {
			day.Readings = append(day.Readings, eastern.Reading{Reference: plain(m[2]), Service: service, Source: m[1]})
		}
	}
	for _, line := range br.Split(s, -1) {
		name := plain(line)
		if name != "" {
			if len(name) > maxHeadingBytes {
				return nil, fmt.Errorf("commemoration %d on %s has %d bytes (limit %d)", len(day.Commemorations)+1, date, len(name), maxHeadingBytes)
			}
			if strings.ContainsRune(name, utf8.RuneError) {
				return nil, fmt.Errorf("invalid character in commemoration %d on %s", len(day.Commemorations)+1, date)
			}
			day.Commemorations = append(day.Commemorations, name)
			for _, m := range lifeRef.FindAllStringSubmatch(line, -1) {
				day.Lives[name] = append(day.Lives[name], m[1])
			}
		}
	}
	if len(day.Commemorations) == 0 {
		return nil, fmt.Errorf("no commemorations on %s", date)
	}
	return day, nil
}

func save(name string, b []byte) {
	if err := os.WriteFile(name+".tmp", b, 0644); err != nil {
		log.Fatal(err)
	}
	if err := os.Rename(name+".tmp", name); err != nil {
		log.Fatal(err)
	}
}
func main() {
	cachedOnly := flag.Bool("cached-only", false, "import missing dates from saved responses without network access")
	flag.Parse()
	if err := os.MkdirAll(".oc-cache", 0755); err != nil {
		log.Fatal(err)
	}
	if err := run(*cachedOnly); err != nil {
		log.Fatal(err)
	}
}
func run(cachedOnly bool) error {
	days, err := eastern.LoadDays(eastern.DailyDir)
	if err != nil {
		return err
	}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 1, 0)
	// Check the reported discrepancy and its anniversary first.
	order := []time.Time{start.AddDate(0, 0, 13), start.AddDate(1, 0, 13), start.AddDate(0, 0, 14), start.AddDate(0, 0, 12), start.AddDate(0, 0, 3)}
	for t := start; t.Before(end); t = t.AddDate(0, 0, 1) {
		order = append(order, t)
	}
	for _, t := range order {
		key := t.Format(time.DateOnly)
		if _, found := days[key]; found {
			continue
		}

		path := fmt.Sprintf("/public/jsc/ppp.php?month=%d&today=%d&year=%d&dt=1&header=1&lives=1&trp=0&scripture=1&lang=", t.Month(), t.Day(), t.Year())
		cache := ".oc-cache/" + key + ".html"
		raw, err := os.ReadFile(cache)
		if os.IsNotExist(err) || err == nil && len(raw) == 0 {
			if cachedOnly {
				continue
			}
			if err == nil && len(raw) == 0 {
				path = strings.Replace(path, "trp=0", "trp=1", 1)
			}
			raw = eastern.Download(path)
			save(cache, raw)
		} else if err != nil {
			return err
		}
		names, err := parse(t, raw)
		if err != nil {
			return err
		}
		days[key] = *names
		if err := eastern.SaveMonth(eastern.DailyDir, key[:7], days); err != nil {
			return err
		}
		log.Printf("%d/396  %s  %d entries", len(days), key, len(names.Commemorations))
	}
	return nil
}
