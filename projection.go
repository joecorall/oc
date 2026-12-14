package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joecorall/oc/internal/snapshot"
)

// Supplement the Julian computus with the Slavic reading schedule for
// years without published Serbian Sunday notes. Never reuse prior year rows.
func forecast(y int) error {
	path := fmt.Sprintf("data/calendar/readings/%d.json", y)
	if _, e := os.Stat(fmt.Sprintf("data/calendar/sundays/%d.txt", y)); e == nil {
		return fmt.Errorf("use make references for a year with a Serbian table")
	}
	out := map[string]Witness{}
	for t := jan(y); t.Year() == y; t = t.AddDate(0, 1, 0) {
		raw, e := fetch(t.Format("https://orthocal.info/api/julian/2006/1/"), fmt.Sprint("oc", int(t.Month())))
		if e != nil {
			return e
		}
		var sl []Slavic
		if e = json.Unmarshal(raw, &sl); e != nil {
			return e
		}
		if len(sl) != t.AddDate(0, 1, -1).Day() {
			return fmt.Errorf("incomplete month %s", t)
		}
		for i, s := range sl {
			date := t.AddDate(0, 0, i)
			if fixed(date) != fmt.Sprintf("%02d-%02d", s.Month, s.Day) || len(s.Readings) == 0 {
				return fmt.Errorf("mismatch for %s", date)
			}
			for j, l := range s.Readings {
				if !strings.Contains(l.Display, "Composite") {
					s.Readings[j].Display = strings.ReplaceAll(l.Display, ".", ":")
				}
			}
			out[date.Format(time.DateOnly)] = Witness{Orthocal: s}
		}
	}
	return snapshot.JSON(path, out)
}

type Feast struct{ Date, Name string }

// Keep fixed and movable cycles independent. Coincidences have both entries.
// No annual lectionary, feast transfers or fasting exceptions are implied.
func feasts(year int) []Feast {
	fixedDays := map[string]string{
		"01-01": "Circumcision of the Lord", "06-24": "Nativity of St. John the Baptist",
		"08-29": "Beheading of St. John the Baptist", "10-01": "Protection of the Theotokos",
		"12-25": "Nativity of Christ", "01-06": "Theophany", "01-14": "St. Sava of Serbia",
		"02-02": "Meeting of the Lord", "03-25": "Annunciation", "04-23": "St. George",
		"06-15": "Vidovdan · St. Lazar of Serbia", "06-29": "Apostles Peter and Paul",
		"08-06": "Transfiguration", "08-15": "Dormition", "09-08": "Nativity of the Theotokos",
		"09-14": "Exaltation of the Cross", "11-21": "Entrance of the Theotokos", "12-06": "St. Nicholas",
	}
	movable := map[int]string{
		-70: "Publican and Pharisee", -49: "Forgiveness Sunday", -48: "Clean Monday",
		-8: "Lazarus Saturday", -7: "Palm Sunday", -3: "Holy Thursday", -2: "Holy Friday", -1: "Holy Saturday",
		0: "Pascha", 7: "Thomas Sunday", 39: "Ascension", 49: "Pentecost", 56: "All Saints",
	}
	var result []Feast
	pa := pascha(year)
	for d := jan(year); d.Year() == year; d = d.AddDate(0, 0, 1) {
		for _, name := range []string{movable[int(d.Sub(pa).Hours()/24)], fixedDays[fixed(d)]} {
			if name != "" {
				result = append(result, Feast{d.Format(time.DateOnly), name})
			}
		}
	}
	return result
}

func planner(start, end int) map[int][]Feast {
	out := map[int][]Feast{}
	for y := start; y <= max(end, 2100); y++ {
		out[y] = feasts(y)
	}
	return out
}
