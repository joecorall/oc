package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"slices"
	"strings"
	"testing"
)

func TestJulianPage(t *testing.T) {
	s := site{}
	life := Life{Heading: "A & B", Text: "First\n\nSecond <script>\n\n### Heading"}
	book := map[string]PrologueDay{"02-29": {Lives: []Life{life}, Homily: "Sunday"}}
	dir := &SaintDirectory{Lives: map[string]*Biography{"account": {Fixed: "02-29", Heading: life.Heading, Media: []string{"portrait"}}}}
	media := &Media{Icons: map[string]*Icon{"portrait": {Image: "icons/portrait.webp", URI: "#media/portrait", Title: "A & B"}}}
	if err := s.fixedPages(book, dir, media); err != nil {
		t.Fatal(err)
	}
	page := string(s["days/02-29/index.html"])
	for _, want := range []string{`href="../../#media/portrait"`, `src="../../icons/portrait.webp"`, `alt="A &amp; B"`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, want := range []string{`data-fixed="02-29"`, `<article id="account"><h2>A &amp; B</h2>`, `First</p><p class="text prose">Second &lt;script&gt;`, `<h3>Heading</h3>`, `id="Homily"`, "CC BY-SA 4.0"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestMonthlyCalendarsAndSharedLives(t *testing.T) {
	s := site{}
	days := []Day{
		{Date: "2026-12-17", Fixed: "12-04", Tone: 1},
		{Date: "2027-01-17", Fixed: "01-04", Tone: 2},
		{Date: "2027-12-17", Fixed: "12-04", Tone: 3},
	}
	dir := &SaintDirectory{
		Dates:  map[string]map[string][]string{},
		People: map[string]*Saint{"shared": {Lives: []string{"shared-life"}}, "local": {}},
		Lives:  map[string]*Biography{"shared-life": {Fixed: "12-04", Text: "once only", Subjects: []string{"shared"}}},
	}
	for _, d := range days {
		dir.Dates[d.Date] = map[string][]string{"Orthocal": {"shared"}}
	}
	dir.Dates["2026-12-17"]["Serbian"] = []string{"local"}
	if err := s.calendarFiles(days, nil, dir, &Media{}); err != nil {
		t.Fatal(err)
	}
	for _, d := range days {
		var block struct{ Days []pageDay }
		if err := json.Unmarshal(s["months/"+d.Date[:7]+".json"], &block); err != nil {
			t.Fatal(err)
		}
		if len(block.Days) != 1 || block.Days[0].Date != d.Date || block.Days[0].Tone != d.Tone {
			t.Fatal("lost civil day", d.Date)
		}
	}
	common, december := s["catalog.json"], s["saints/12.json"]
	if !bytes.Contains(common, []byte(`"shared-life"`)) || bytes.Contains(common, []byte("once only")) ||
		!bytes.Contains(december, []byte(`"local"`)) || bytes.Contains(december, []byte(`"shared"`)) {
		t.Fatal("expected one common account and a separate December authority")
	}
}

func TestChapterFiles(t *testing.T) {
	const last = chaptersPerFile
	const next = last + 1
	s := site{}
	chapters, err := s.bibleFiles(&Scripture{Editions: map[string]bible{
		"eng-web": {"MAT": {last: {1: "English"}, next: {1: "next"}}},
		"srp1868": {"MAT": {last: {1: "Serbian"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(chapters["MAT"], []int{last, next}) || len(s) != 2 {
		t.Fatal(chapters)
	}
	var block chapterBlock
	if err := json.Unmarshal(s["bible/MAT-0.json"], &block); err != nil {
		t.Fatal(err)
	}
	if block["eng-web"][last][1] != "English" || block["srp1868"][last][1] != "Serbian" || block["eng-web"][next] != nil || !bytes.Contains(s["bible/MAT-1.json"], []byte("next")) {
		t.Fatal("lost translation or incorrect boundary", block)
	}
}

func TestInstallableCalendar(t *testing.T) {
	s := site{}
	if err := s.readerAssets(); err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Name, Display string
		ShortName     string `json:"short_name"`
		StartURL      string `json:"start_url"`
		Icons         []struct{ Src, Sizes, Purpose string }
	}
	if err := json.Unmarshal(s["manifest.webmanifest"], &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "Orthodox Christianity Calendar" || manifest.ShortName != manifest.Name || manifest.StartURL != "./" || manifest.Display != "standalone" {
		t.Fatal("unexpected app identity or launch settings", manifest)
	}
	sizes := map[string]bool{}
	for _, icon := range manifest.Icons {
		cfg, err := png.DecodeConfig(bytes.NewReader(s[icon.Src]))
		if err != nil {
			t.Fatalf("%s: %v", icon.Src, err)
		}
		if icon.Sizes != fmt.Sprintf("%dx%d", cfg.Width, cfg.Height) {
			t.Errorf("incorrect dimensions for %s", icon.Src)
		}
		if icon.Purpose == "" || icon.Purpose == "any" {
			sizes[icon.Sizes] = true
		}
	}
	if !sizes["192x192"] || !sizes["512x512"] {
		t.Fatal("missing Android launcher icons")
	}
}
