package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/joecorall/oc/internal/eastern"
)

type site map[string][]byte

func (s site) json(name string, data any) error {
	raw, err := json.Marshal(data)
	if err == nil {
		s[name] = raw
	}
	return err
}

var paragraphBreak = regexp.MustCompile(`\n\s*\n`)

func bookParagraphs(text string) []Paragraph {
	var parts []Paragraph
	for _, line := range paragraphBreak.Split(text, -1) {
		kind := "text"
		if strings.HasPrefix(line, "###") {
			kind = "heading"
		}
		line = strings.TrimSpace(strings.ReplaceAll(strings.TrimLeft(line, "#"), "*", ""))
		if line != "" {
			parts = append(parts, Paragraph{Kind: kind, Text: line})
		}
	}
	return parts
}

// Each fixed commemoration is shared across civil years. Preserve the edition's
// order and use the existing biography keys as fragment IDs.
func (s site) fixedPages(book map[string]PrologueDay, dir *SaintDirectory, media *Media) error {
	tpl, err := template.New("day.tmpl").Funcs(template.FuncMap{"paragraphs": bookParagraphs}).ParseFiles("day.tmpl")
	if err != nil {
		return err
	}
	keys := map[string]string{}
	for id, l := range dir.Lives {
		if l.Fixed != "" {
			keys[l.Fixed+"|"+l.Heading] = id
		}
	}
	type article struct {
		Key, Heading, Text string
		Images             []*Icon
	}
	for fixed, day := range book {
		var lives []article
		for _, l := range day.Lives {
			key := keys[fixed+"|"+l.Heading]
			if key == "" {
				return fmt.Errorf("missing account on %s: %s", fixed, l.Heading)
			}
			a := article{Key: key, Heading: l.Heading, Text: l.Text}
			for _, id := range dir.Lives[key].Media {
				a.Images = append(a.Images, media.Icons[id])
			}
			lives = append(lives, a)
		}
		chapters := []Paragraph{{"Hymn", day.Hymn}, {"Reflection", day.Reflection}, {"Contemplation", day.Contemplation}, {"Homily", day.Homily}}
		var page bytes.Buffer
		if err := tpl.Execute(&page, map[string]any{"Date": fixed, "Lives": lives, "Chapters": chapters}); err != nil {
			return err
		}
		s["days/"+fixed+"/index.html"] = page.Bytes()
	}
	return nil
}

// Leave room for individual artwork files in the Pages upload.
const chaptersPerFile = 24

type chapterBlock map[string]map[int]map[int]string

// Store the text once per verse. Keep corresponding chapters of all available
// editions together so a language change doesn't need another request.
func (s site) bibleFiles(scripture *Scripture) (map[string][]int, error) {
	chapters := map[string][]int{}
	blocks := map[string]chapterBlock{}
	for edition, bible := range scripture.Editions {
		for book, content := range bible {
			for chapter, verses := range content {
				key := fmt.Sprintf("bible/%s-%d.json", book, (chapter-1)/chaptersPerFile)
				if blocks[key] == nil {
					blocks[key] = chapterBlock{}
				}
				if blocks[key][edition] == nil {
					blocks[key][edition] = map[int]map[int]string{}
				}
				blocks[key][edition][chapter] = verses
				chapters[book] = append(chapters[book], chapter)
			}
		}
	}
	for code, list := range chapters {
		slices.Sort(list)
		chapters[code] = slices.Compact(list)
	}
	for name, data := range blocks {
		if err := s.json(name, data); err != nil {
			return nil, err
		}
	}
	return chapters, nil
}

func (s site) calendarFiles(days []Day, daily map[string]eastern.Day, dir *SaintDirectory, icons *Media) error {
	type calendarMonth struct {
		Days    []pageDay
		Eastern map[string]eastern.Day
		Dates   map[string]map[string][]string
	}
	months := map[string]*calendarMonth{}
	first := map[string]string{}
	monthsByID := map[string]string{}
	for _, d := range pageDays(days) {
		month := d.Date[:7]
		if months[month] == nil {
			months[month] = &calendarMonth{Eastern: map[string]eastern.Day{}, Dates: map[string]map[string][]string{}}
		}
		block := months[month]
		block.Days = append(block.Days, d)
		if local, ok := daily[d.Date]; ok {
			local.Lives = nil
			block.Eastern[d.Date] = local
		}
		block.Dates[d.Date] = dir.Dates[d.Date]
		for _, ids := range dir.Dates[d.Date] {
			for _, key := range ids {
				m := d.Fixed[:2]
				if old, ok := monthsByID[key]; ok && old != m {
					m = ""
				}
				monthsByID[key] = m
				if first[key] == "" {
					first[key] = d.Date
				}
			}
		}
	}
	for month, block := range months {
		if err := s.json("months/"+month+".json", block); err != nil {
			return err
		}
	}
	for _, icon := range icons.Icons {
		s[icon.Image] = icon.webp
	}
	// Only direct bookmarks need the reverse index and historical redirects.
	if err := s.json("links.json", map[string]any{"Redirects": dir.Redirects, "First": first}); err != nil {
		return err
	}
	return s.catalogFiles(dir, monthsByID)
}

// A person can be commemorated in several months. Put such records and any
// shared accounts in the common catalogue so every URI has exactly one owner.
func (s site) catalogFiles(dir *SaintDirectory, months map[string]string) error {
	type catalog struct {
		People map[string]*Saint
		Lives  map[string]Biography
	}
	parts := map[string]catalog{}
	for i := 0; i <= 12; i++ {
		m := fmt.Sprintf("%02d", i)
		if i == 0 {
			m = ""
		}
		parts[m] = catalog{map[string]*Saint{}, map[string]Biography{}}
	}
	for id, p := range dir.People {
		parts[months[id]].People[id] = p
	}
	for id, l := range dir.Lives {
		copy := *l
		month := ""
		if l.Fixed != "" {
			month = l.Fixed[:2]
			copy.Text = "" // already in the Julian HTML page
		} else if l.Orthocal != nil {
			month = months[l.Subjects[0]]
		}
		for _, key := range l.Subjects {
			if months[key] != month {
				month = ""
				break
			}
		}
		parts[month].Lives[id] = copy
	}
	for month, part := range parts {
		name := "catalog.json"
		if month != "" {
			name = "saints/" + month + ".json"
		}
		if err := s.json(name, part); err != nil {
			return err
		}
	}
	return nil
}

var appAssets = []string{"manifest.webmanifest", "sw.js", "app/favicon.svg", "app/icon-192.png", "app/icon-512.png"}

// The calendar, standalone lives and Bible share their typography. Keep
// the reader independent of calendar data and load verses only on demand.
func (s site) readerAssets() error {
	for _, name := range append([]string{"bible.js", "type.css", "type.js", "reader/index.html", "reader/reader.css", "reader/reader.js"}, appAssets...) {
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		s[strings.Replace(name, "reader/", "bible/", 1)] = raw
	}
	for _, family := range []string{"literata", "inter"} {
		for _, suffix := range []string{"OFL.txt", "latin.woff2", "latin-ext.woff2", "cyrillic.woff2", "cyrillic-ext.woff2", "greek.woff2", "greek-ext.woff2"} {
			path := "fonts/" + family + "-" + suffix
			raw, err := os.ReadFile("data/" + path)
			if err != nil {
				return err
			}
			s[path] = raw
		}
	}
	return nil
}
