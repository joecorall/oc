package main

import (
	"fmt"
	"os"
	"time"
)

type Event struct{ Title, Source string }
type Region struct {
	PrayerRule string
	Name       string
	Events     map[string]Event
	Annual     map[string]Entry
	Decisions  map[string]Day
}

func region(id string, p Profile, y int) (Region, error) {
	r := Region{Name: p.Name, PrayerRule: p.PrayerRule, Events: p.Events, Annual: map[string]Entry{}, Decisions: map[string]Day{}}
	if p.CalendarType != "Julian" {
		return r, fmt.Errorf("unsupported calendar %s", p.CalendarType)
	}
	if p.Calendar != "" {
		path := fmt.Sprintf("data/calendar/%s/%d.json", id, y)
		if _, e := os.Stat(path); e != nil {
			if os.IsNotExist(e) && y > 2035 {
				return r, nil
			}
			return r, e
		}
		load(path, &r.Annual)
		for _, entry := range r.Annual {
			if entry.Headline != nil {
				*entry.Headline = normalizedHeadline(*entry.Headline)
			}
		}
		for t := jan(y); t.Year() == y; t = t.AddDate(0, 0, 1) {
			if _, ok := r.Annual[t.Format(time.DateOnly)]; !ok {
				return r, fmt.Errorf("missing %s day %v", id, t)
			}
		}
	}
	return r, nil
}

func buildYear(y int, p Profile, library Library) ([]Day, error) {
	var books Books
	load(p.Books, &books)
	var refs map[string]Witness
	load(fmt.Sprintf("data/calendar/readings/%d.json", y), &refs)
	projected := refs[jan(y).Format(time.DateOnly)].Serbian.Source == ""
	if !projected {
		if e := sundayTable(y, &books); e != nil {
			return nil, e
		}
	}
	var days []Day
	for t := jan(y); t.Year() == y; t = t.AddDate(0, 0, 1) {
		k := t.Format(time.DateOnly)
		d := resolve(t, p, books, Entry{}, "")
		w, ok := refs[k]
		if !ok || len(w.Orthocal.Readings) == 0 || (!projected && w.Serbian.Commemorations == "") || fmt.Sprintf("%02d-%02d", w.Orthocal.Month, w.Orthocal.Day) != d.Fixed {
			return nil, fmt.Errorf("missing references %s", k)
		}
		d.Projected = projected
		enrich(&d, t, library, w)
		d.finalize()
		days = append(days, d)
	}
	return days, nil
}

func applyRegion(days []Day, p Profile, r Region, parish string) error {
	if e := applyOrdo(days, p.Ordo); e != nil {
		return e
	}
	for i := range days {
		d := &days[i]
		d.Entry = r.Annual[d.Date]
		d.Event = r.Events[d.Date]
		t, e := time.Parse(time.DateOnly, d.Date)
		if e != nil {
			return e
		}
		d.Source = t.Format(p.Calendar)
		if d.Source != "" && len(r.Annual) == 0 {
			d.Source = ""
		}
		if rows := p.Parishes[parish][d.Date]; len(rows) > 0 {
			d.Readings = append(append([]Reading{}, rows...), d.Readings...)
		}
		if d.Decision != nil || len(p.Parishes[parish][d.Date]) > 0 {
			d.Extra = nil
			d.finalize()
			r.Decisions[d.Date] = *d
		}
	}
	return nil
}
