package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
)

// Keep calendar arithmetic, parser and registry tests runnable from source.
// Snapshot integration tests run after setup or a local archive restore.
func requireData(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Skipf("missing %s (make setup or make restore)", path)
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

func TestYear(t *testing.T) {
	requireData(t, "eastern-america-2026.json")
	var annual map[string]Entry
	load("eastern-america-2026.json", &annual)
	var profiles map[string]Profile
	load("profiles.json", &profiles)
	var books Books
	load("serbian.json", &books)
	check(sundayTable(2026, &books))
	p := profiles["eastern-america"]
	for day := jan(2026); day.Year() == 2026; day = day.AddDate(0, 0, 1) {
		k := day.Format(time.DateOnly)
		a, ok := annual[k]
		if !ok || fixed(day) != day.AddDate(0, 0, -13).Format("01-02") {
			t.Fatal(k)
		}
		d := resolve(day, p, books, a, "example")
		switch k {
		case "2026-04-12":
			if d.Offset != 0 || d.Cycle != "Pentecostarion" {
				t.Fatal(d)
			}
		case "2026-11-29":
			if d.Sunday != 26 || d.Readings[0].Epistle != "Ephesians 5:8-19" || d.Readings[1].Epistle != "Ephesians 5:9-19" {
				t.Fatal(d)
			}
		case "2026-12-12":
			if *a.Fasting != "Fast: wine & oil" || len(d.Readings) != 0 {
				t.Fatal(d)
			}
		case "2026-12-13":
			if d.Sunday != 28 || d.Readings[0].Gospel != "Luke 18:18-27" || d.Source != "https://www.easterndiocese.org/calendar/2026/12/" {
				t.Fatal(d)
			}
		}
	}
}
func TestImport(t *testing.T) {
	if parseMonth("JANUARY 2026", jan(2026), map[string]Entry{}) == nil {
		t.Fatal("accepted empty calendar")
	}
	if os.Getenv("MONTHS") == "" {
		t.Skip("set MONTHS to compare saved HTML")
	}
	out := map[string]Entry{}
	for i := 0; i < 12; i++ {
		raw, e := os.ReadFile(fmt.Sprintf("%s/%02d", os.Getenv("MONTHS"), i+1))
		if e != nil {
			t.Fatal(e)
		}
		if e = parseMonth(string(raw), jan(2026).AddDate(0, i, 0), out); e != nil {
			t.Fatal(e)
		}
	}
	var annual map[string]Entry
	load("eastern-america-2026.json", &annual)
	for k, v := range annual {
		if v.Headline != nil {
			*v.Headline = normalizedHeadline(*v.Headline)
		}
		if !reflect.DeepEqual(v, out[k]) {
			a, _ := json.Marshal(out[k])
			t.Errorf("%s %s", k, a)
		}
	}
}

func TestAnnualReferences(t *testing.T) {
	requireData(t, "data/calendar-2026.json", "data/services.json", "data/eng-web.json")
	var sources map[string]Witness
	var books Books
	var library Library
	var scripture bible
	load("data/calendar-2026.json", &sources)
	load("serbian.json", &books)
	load("data/services.json", &library)
	load("data/eng-web.json", &scripture)
	if err := sundayTable(2026, &books); err != nil {
		t.Fatal(err)
	}
	count := 0
	for x := jan(2026); x.Year() == 2026; x = x.AddDate(0, 0, 1) {
		d := resolve(x, Profile{}, books, Entry{}, "")
		enrich(&d, x, library, sources[d.Date])
		d.finalize()
		if d.Fixed != fmt.Sprintf("%02d-%02d", d.Orthocal.Month, d.Orthocal.Day) || len(d.Orthocal.Readings) == 0 || d.Serbian.Commemorations == "" {
			t.Fatal(d.Date)
		}
		if d.Cycle == "Pentecostarion" && len(d.MovableServices) == 0 {
			t.Fatal("missing book", d.Date)
		}
		if x.Weekday() == 0 {
			count++
			if d.Authority != "Serbian calendar" || len(d.General) < 2 {
				t.Fatal(d.Date)
			}
			for _, l := range d.General {
				if len(scripture.passage(l.Display)) == 0 {
					t.Errorf("missing Sunday text on %s: %s", d.Date, l.Display)
				}
			}
			if d.Matins != "" && len(scripture.passage(d.Matins)) == 0 {
				t.Error(d.Date, d.Matins)
			}
		}
		switch d.Date {
		case "2026-02-01":
			if d.Cycle != "Triodion" || d.Offset != -70 || len(d.MovableServices) != 1 {
				t.Fatal(d)
			}
		case "2026-02-15":
			if len(d.General) != 4 || d.General[2].Display != "Hebrews 7:7-17" {
				t.Fatal(d.General)
			}
		case "2026-02-18":
			if len(d.General) != 0 {
				t.Fatal("invented readings on a non-liturgy day")
			}
		case "2026-04-11":
			if d.Cycle != "Triodion" || len(d.MovableServices) < 2 {
				t.Fatal(d)
			}
		case "2026-06-07":
			if d.Offset != 56 || d.Cycle != "Pentecostarion" {
				t.Fatal(d)
			}
		case "2026-12-12":
			if d.Serbian.Fast != "риба" || d.Orthocal.Exception != "Fish, Wine and Oil are Allowed" {
				t.Fatal(d)
			}
		case "2026-12-13":
			if d.Tone != 3 || d.OrthocalURL != "https://orthocal.info/readings/slavic/julian/lxx2012-web/2026/12/13/" || d.Prologue != "https://prologue.orthodox.cn/November30.htm" || d.FixedServices[0].URL != "https://st-sergius.org/services/Emenaion/11-30.pdf" {
				t.Fatal(d)
			}
		}
	}
	if count != 52 {
		t.Fatal(count)
	}
	if len(scripture.passage("Luke 18:18-27")) != 10 || len(scripture.passage("Hebrews 11:9-10,17-23,32-40")) != 18 || len(scripture.passage("Luke 18:17-1000")) != 0 {
		t.Fatal("verse ranges")
	}
}

func TestOrdo(t *testing.T) {
	pair := Reading{Epistle: "Romans 1:1", Gospel: "Luke 1:1", Scope: "reference"}
	local := Reading{Epistle: "Acts 1:1", Gospel: "Mark 1:1", Scope: "parish"}
	for _, mode := range []string{"add", "replace", "transfer"} {
		days := []Day{{Date: "one", Readings: []Reading{pair}}, {Date: "two", Readings: []Reading{local, {Epistle: "James 1:1", Gospel: "John 1:1", Scope: "reference"}}}}
		if e := applyOrdo(days, map[string]Rubric{"two": {Mode: mode, Source: "test", From: "one", Readings: []Reading{pair}}}); e != nil {
			t.Fatal(e)
		}
		for i := range days {
			days[i].finalize()
		}
		if (mode == "transfer") != (len(days[0].General) == 0) || days[1].Local[0].Display != "Acts 1:1" || (mode == "replace") != (len(days[1].General) == 2) {
			t.Fatal(mode, days)
		}
	}
	if applyOrdo([]Day{{Date: "one"}, {Date: "two"}}, map[string]Rubric{"two": {Mode: "transfer", Source: "test", From: "one", Readings: []Reading{pair}}}) == nil {
		t.Error("transferred a reading absent from the source date")
	}
}

func TestRostovIndex(t *testing.T) {
	requireData(t, "data/lives.json")
	var lives map[string][]int
	load("data/lives.json", &lives)
	if len(lives) != 366 || lives["11-30"][0] != 1059 {
		t.Fatal("Rostov book index")
	}
}
func TestCalendarEdges(t *testing.T) {
	if fixed(time.Date(2100, 3, 14, 0, 0, 0, 0, time.UTC)) != "02-29" {
		t.Fatal("Julian leap day")
	}
	for _, s := range []string{"2024-05-05", "2025-04-20", "2026-04-12", "2027-05-02"} {
		day, _ := time.Parse(time.DateOnly, s)
		if !pascha(day.Year()).Equal(day) {
			t.Fatal(s)
		}
	}
}

func TestMissingOrthoDay(t *testing.T) {
	if combine(jan(2026), nil, []byte("[]"), map[string]Witness{}) == nil {
		t.Fatal("incomplete month accepted")
	}
}

func TestFeastHeadline(t *testing.T) {
	for input, want := range map[string]string{
		"St. Barbara St. Alexander Hotovitsky":                   "St. Barbara; St. Alexander Hotovitsky",
		"St. Xenia of St. Petersburg":                            "St. Xenia of St. Petersburg",
		"<b>St. Barbara</b><br><br />St. John<BR/>St. Gennadius": "St. Barbara; St. John; St. Gennadius",
		"St. Barbara; St. John":                                  "St. Barbara; St. John",
	} {
		got, err := field(`<div class="cal_day_feast">`+input+"</div>", "feast")
		if err != nil || got == nil || *got != want {
			t.Errorf("field(%q) = %v, %v, want %q", input, got, err, want)
		}
	}
}
