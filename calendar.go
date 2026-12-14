package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Rubric struct {
	// A dated diocesan order can add to or replace a service, or move it.
	Source, From, Mode, Note string
	Readings                 []Reading
}

func sundayTable(year int, b *Books) error {
	bytes, e := os.ReadFile(fmt.Sprintf("data/calendar/sundays/%d.txt", year))
	if e != nil {
		return e
	}
	for n, r := range strings.Split(string(bytes), "\n") {
		if r == "" || strings.HasPrefix(r, "#") {
			continue
		}
		f := strings.Split(r, "|")
		k := fmt.Sprintf("%d-%s", year, f[0])
		t, e := time.Parse(time.DateOnly, k)
		if e != nil || t.Weekday() != time.Sunday || len(f) < 5 || len(f)%2 != 1 || len(b.Lectionary[k]) != 0 {
			return fmt.Errorf("invalid Sunday line %d", n+1)
		}
		tone, e := strconv.Atoi(f[1])
		if e != nil || tone < 0 || tone > 8 {
			return fmt.Errorf("invalid tone %s", k)
		}
		for i := 3; i < len(f); i += 2 {
			b.Lectionary[k] = append(b.Lectionary[k], Reading{"reference", sourceURL(t), f[i], f[i+1], f[2], tone})
		}
	}
	for t := jan(year); t.Year() == year; t = t.AddDate(0, 0, 1) {
		if t.Weekday() == 0 && len(b.Lectionary[t.Format(time.DateOnly)]) == 0 {
			return fmt.Errorf("missing Sunday %v", t)
		}
	}
	return nil
}

func enrich(d *Day, t time.Time, b Library, w Witness) {
	d.Witness = w
	s := w.Orthocal
	d.OrthocalURL = "https://orthocal.info/readings/slavic/julian/lxx2012-web/" + t.Format("2006/1/2/")
	d.Prologue = fmt.Sprintf("https://prologue.orthodox.cn/%s%d.htm", time.Month(s.Month), s.Day)
	d.Tone = s.Tone
	for _, r := range d.Readings {
		if r.Scope == "reference" {
			d.Tone = r.Tone
			d.Matins = r.Matins
			break
		}
	}
	d.Morning = prayerKey(*d, false)
	d.Evening = prayerKey(*d, true)
	d.FixedServices = b.Menaion[d.Fixed]
	key := fmt.Sprint(d.Offset)
	switch d.Cycle {
	case "Triodion":
		d.MovableServices = b.Triodion[key]
	case "Pentecostarion":
		d.MovableServices = b.Pentecostarion[key]
	}
	d.ToneServices = b.Octoechos[fmt.Sprintf("%d-%d", d.Tone, t.Weekday()+1)]
}

// Apply explicit annual decisions before parish observations. Transfers copy
// only the specified service. Original source rows remain in the comparison.
func applyOrdo(days []Day, orders map[string]Rubric) error {
	index := map[string]*Day{}
	for i := range days {
		index[days[i].Date] = &days[i]
	}
	taken := map[string]bool{}
	for k, o := range orders {
		d := index[k]
		if d == nil {
			continue
		}
		if o.Source == "" {
			return fmt.Errorf("missing ordo source on %s", k)
		}
		rows := slices.Clone(o.Readings)
		if len(rows) == 0 && o.Mode != "replace" {
			return fmt.Errorf("missing readings for %s", k)
		}
		for _, r := range rows {
			if r.Epistle == "" || r.Gospel == "" {
				return fmt.Errorf("incomplete reading pair for %s", k)
			}
		}
		if o.Mode == "transfer" {
			from := index[o.From]
			if from == nil || from == d || taken[o.From] || orders[o.From].Mode != "" || len(rows) == 0 {
				return fmt.Errorf("invalid transfer on %s", k)
			}
			available := from.selected(false)
			for _, r := range rows {
				for _, ref := range []Lesson{{"Epistle", r.Epistle, ""}, {"Gospel", r.Gospel, ""}} {
					i := slices.IndexFunc(available, func(l Lesson) bool { return l.Source == ref.Source && l.Display == ref.Display })
					if i < 0 {
						return fmt.Errorf("transfer %s has no %s on %s", k, ref.Display, o.From)
					}
					available = slices.Delete(available, i, i+1)
				}
			}
			taken[o.From] = true
			from.Decision = &Rubric{Source: o.Source, Mode: "outgoing", Note: "Transferred to " + k, Readings: rows}
		} else if o.Mode != "add" && o.Mode != "replace" {
			return fmt.Errorf("unknown ordo mode %q", o.Mode)
		}
		for i := range rows {
			rows[i].Source = o.Source
			rows[i].Scope = "diocese"
		}
		o.Readings = rows
		d.Decision = &o
	}
	return nil
}

// Orthocal's "Gospel" and "Epistle" categories also contain readings
// for other services. Keep these visible without assigning them to Liturgy.
func (d Day) otherService(l Lesson) bool {
	if l.Source != "Epistle" && l.Source != "Gospel" {
		return true
	}
	if slices.Contains(d.Orthocal.Notes, "No Liturgy") || d.Cycle == "Triodion" && d.Offset == -2 {
		return true
	}
	switch l.Description {
	case "at Vespers", "Vespers", "At the Blessing of Waters", "Blessing of Waters", "Bridegroom", "At the Washing of the Feet", "After the Washing of the Feet", "Presanctified":
		return true
	}
	return false
}

func (d Day) selected(parish bool) []Lesson {
	var local, regular []Lesson
	pair := func(r Reading) []Lesson { return []Lesson{{"Epistle", r.Epistle, ""}, {"Gospel", r.Gospel, ""}} }
	for _, r := range d.Readings {
		if r.Scope == "parish" {
			local = append(local, pair(r)...)
		} else {
			regular = append(regular, pair(r)...)
		}
	}
	if parish && len(local) > 0 {
		return local
	}
	if len(regular) == 0 {
		for _, l := range d.Orthocal.Readings {
			if !d.otherService(l) {
				regular = append(regular, l)
			}
		}
	}
	if o := d.Decision; o != nil {
		if o.Mode == "replace" {
			regular = nil
		}
		for _, r := range o.Readings {
			if o.Mode == "outgoing" {
				for _, l := range pair(r) {
					i := slices.IndexFunc(regular, func(x Lesson) bool { return x.Source == l.Source && x.Display == l.Display })
					if i >= 0 {
						regular = slices.Delete(regular, i, i+1)
					}
				}
			} else {
				regular = append(regular, pair(r)...)
			}
		}
	}
	return regular
}

func (d *Day) finalize() {
	for _, l := range d.Orthocal.Readings {
		if d.otherService(l) && !(d.Matins != "" && strings.Contains(l.Source, "Matins Gospel")) {
			d.Extra = append(d.Extra, l)
		}
	}
	d.General = d.selected(false)
	d.Local = d.selected(true)
	d.Authority = "Orthocal · Julian"
	if d.Matins != "" || slices.ContainsFunc(d.Readings, func(r Reading) bool { return r.Scope == "reference" }) {
		d.Authority = "Serbian calendar"
	}
	if d.Decision != nil {
		d.Authority = "Diocesan order"
	}
}

func references(days []Day) map[string]bool {
	out := map[string]bool{}
	for _, d := range days {
		add := func(ref string) {
			if _, ok := out[ref]; !ok && ref != "" {
				out[ref] = true
			}
		}
		for _, rows := range [][]Lesson{d.Orthocal.Readings, d.General, d.Local} {
			for _, l := range rows {
				add(l.Display)
			}
		}
		add(d.Matins)
		for _, r := range d.Readings {
			add(r.Epistle)
			add(r.Gospel)
		}
	}
	return out
}
