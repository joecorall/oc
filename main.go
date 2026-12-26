package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"slices"
	"time"

	"github.com/joecorall/oc/internal/eastern"
)

type Entry struct {
	Headline *string `json:"headline"`
	Fasting  *string `json:"fasting"`
}
type Reading struct {
	Scope, Source, Epistle, Gospel, Matins string
	Tone                                   int
}
type Profile struct {
	PrayerRule                                  string
	Events                                      map[string]Event
	Name, Church, CalendarType, Calendar, Books string
	ParishNames                                 map[string]string
	Ordo                                        map[string]Rubric
	Parishes                                    map[string]map[string][]Reading
}
type Books struct {
	Synaxarion, Menologion map[string][]string
	Lectionary             map[string][]Reading
}
type Day struct {
	MorningOffice, EveningOffice string `json:",omitempty"`
	Event                        Event
	Projected                    bool
	Entry
	Date, Fixed, Cycle, Source, Pascha string
	Offset, Sunday                     int
	Saints, Lives                      []string
	Morning, Evening                   string
	Witness
	Tone                                         int
	Matins, OrthocalURL, Prologue, Authority     string
	FixedServices, MovableServices, ToneServices []Document
	Decision                                     *Rubric
	General, Local, Extra                        []Lesson
	Readings                                     []Reading
}

func load(path string, v any) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		log.Fatalf("missing %s. Run make setup or make restore for imported data", path)
	}
	check(e)
	check(json.Unmarshal(b, v))
}
func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func jan(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }
func pascha(y int) time.Time {
	d := (19*(y%19) + 15) % 30
	e := (2*(y%4) + 4*(y%7) - d + 34) % 7
	return time.Date(y, 3, 22+d+e+y/100-y/400-2, 0, 0, 0, 0, time.UTC)
}

// Convert Gregorian midnight via the Julian day number.
func fixed(t time.Time) string {
	c := int(t.Unix()/86400) + 2440588 + 32082
	rem := c - 1461*((4*c+3)/1461)/4
	m := (5*rem + 2) / 153
	return fmt.Sprintf("%02d-%02d", (m+2)%12+1, rem-(153*m+2)/5+1)
}
func resolve(t time.Time, p Profile, b Books, a Entry, parish string) Day {
	k := t.Format(time.DateOnly)
	f := fixed(t)
	pa := pascha(t.Year())
	d := Day{Entry: a, Date: k, Fixed: f, Source: t.Format(p.Calendar), Pascha: pa.Format(time.DateOnly), Saints: b.Synaxarion[f]}
	for _, s := range d.Saints {
		d.Lives = append(d.Lives, b.Menologion[s]...)
	}
	d.Offset = int(t.Sub(pa).Hours() / 24)

	switch {
	case d.Offset >= -70 && d.Offset < 0:
		d.Cycle = "Triodion"

	case d.Offset >= 0 && d.Offset <= 56:
		d.Cycle = "Pentecostarion"

	default:
		if d.Offset < -70 {
			d.Offset = int(t.Sub(pascha(t.Year()-1)).Hours() / 24)
		}
		d.Offset -= 49
		d.Cycle = "After Pentecost"
		if t.Weekday() == time.Sunday {
			d.Sunday = d.Offset / 7
		}
	}
	d.Readings = append(slices.Clone(p.Parishes[parish][k]), b.Lectionary[k]...)
	return d
}
func main() {
	action := flag.String("import", "", "sources, services or bible")
	y := flag.Int("year", 2026, "civil year")
	parish := flag.String("parish", "", "empty for diocesan view")
	id := flag.String("diocese", "eastern-america", "profile")
	refresh := flag.Bool("refresh", false, "refresh the diocesan snapshot")
	date := flag.String("date", "", "print one ISO date as JSON")
	serve := flag.String("serve", "", "serve existing ZIP at address")
	verify := flag.Bool("inspect", false, "check upload contents")
	authorities := flag.Bool("authorities", false, "write the offline name authority review as CSV")
	report := flag.Bool("audit", false, "print comparison CSV")
	end := flag.Int("through", 0, "last year in HTML")
	plan := flag.Bool("feasts", false, "calculate nominal feast dates")
	flag.Parse()
	if *y < 1583 || *y > 4099 || *end > 4099 {
		log.Fatal("year must be in 1583–4099")
	}
	if *plan {
		for _, f := range feasts(*y) {
			fmt.Println(f.Date, f.Name)
		}
		return
	}
	if *serve != "" || *verify {
		check(inspect(*serve))
		return
	}
	switch *action {
	case "legacy":
		check(restoreLegacy(flag.Arg(0)))
		return
	case "forecast":
		check(forecast(*y))
		return
	case "prayers":
		check(prayers())
		return
	case "stories":
		check(importStories())
		return
	case "lives":
		check(livesIndex())
		return
	case "missing-bibles":
		check(readBible(true))
		return
	case "bible":
		check(readBible(false))
		return
	case "sources":
		check(refreshSources(*y))
		return
	case "services":
		check(services())
		return
	case "":
	default:
		log.Fatal("unknown import")
	}
	var profiles map[string]Profile
	load("data/calendar/profiles.json", &profiles)
	p, ok := profiles[*id]
	if !ok {
		log.Fatal("unknown diocese")
	}
	if _, ok := p.Parishes[*parish]; *parish != "" && !ok {
		log.Fatal("unknown parish")
	}
	path := fmt.Sprintf("data/calendar/%s/%d.json", *id, *y)
	if *refresh {
		if p.Calendar == "" {
			log.Fatal("no monthly source configured")
		}
		check(refreshYear(p, *y, path))
		return
	}
	var library Library
	load("data/services.json", &library)
	if *end == 0 || *date != "" || *report {
		*end = *y
	}
	if *end < *y {
		log.Fatal("end year precedes start year")
	}
	var offices OfficeLibrary
	if *date != "" {
		load("data/books.json", &offices)
		check(offices.validate(profiles))
	}
	var days []Day
	regions := map[string]Region{}
	for year := *y; year <= *end; year++ {
		base, e := buildYear(year, p, library)
		check(e)
		for slug, profile := range profiles {
			if (*date != "" || *report) && slug != *id {
				continue
			}
			r, e := region(slug, profile, year)
			check(e)
			selected := ""
			if slug == *id {
				selected = *parish
			}
			resolved := slices.Clone(base)
			check(applyRegion(resolved, profile, r, selected))
			if *date != "" {
				for _, d := range resolved {
					if d.Date == *date {
						rule := offices.Rules[profile.PrayerRule]
						d.MorningOffice = "#book/" + rule[d.Morning]
						d.EveningOffice = "#book/" + rule[d.Evening]
						enc := json.NewEncoder(os.Stdout)
						enc.SetIndent("", "  ")
						check(enc.Encode(d))
						return
					}
				}
				log.Fatal("date outside export year or invalid")
			}
			if *report {
				check(audit(os.Stdout, resolved))
				return
			}
			if prev, ok := regions[slug]; ok {
				for k, v := range prev.Annual {
					r.Annual[k] = v
				}
				for k, v := range prev.Decisions {
					r.Decisions[k] = v
				}
			}
			regions[slug] = r
		}
		days = append(days, base...)
	}
	var book Prologue
	load("data/saints/prologue.json", &book)
	prologue, e := book.index()
	check(e)
	for _, d := range days {
		if len(prologue[d.Fixed].Lives) == 0 {
			log.Fatal("missing lives ", d.Fixed)
		}
	}
	offices, e = officeLibrary(profiles)
	check(e)
	tpl, e := template.ParseFiles("index.tmpl", "art.tmpl", "fasting.js")
	check(e)
	license, e := os.ReadFile("data/ORTHOCAL-LICENSE.txt")
	check(e)
	lookup := slices.Clone(days)
	for _, r := range regions {
		for _, d := range r.Decisions {
			lookup = append(lookup, d)
		}
	}
	daily, err := eastern.LoadDays(eastern.DailyDir)
	check(err)
	years := planner(*y, *end)
	icons, err := feastIcons(years)
	check(err)
	directory, err := saintDirectory(days, prologue, daily, icons)
	check(err)
	if *authorities {
		load("data/saints/authority-reviews.json", &directory.reviews)
		check(directory.validateReviews())
		check(directory.writeAuthorities(os.Stdout))
		return
	}
	var extra []string
	for _, d := range days {
		for _, r := range daily[d.Date].Readings {
			extra = append(extra, r.Reference)
		}
	}
	scripture, err := passages(lookup, extra...)
	check(err)
	fmt.Printf("%d references available offline. Composite readings use labeled biblical parallels.\n", len(scripture.Passages))
	files := site{}
	check(files.readerAssets())
	check(files.fixedPages(prologue, directory, icons))
	check(files.calendarFiles(days, daily, directory, icons))
	chapters, err := files.bibleFiles(scripture)
	check(err)
	check(files.json("bible/books.json", map[string]any{
		"Books": scripture.Books, "Chapters": chapters, "ChaptersPerFile": chaptersPerFile, "Metadata": scripture.Metadata,
	}))
	check(files.json("reader.json", map[string]any{
		"Offices": offices, "Regions": regions, "Icons": icons, "Feasts": years,
		"Metadata": scripture.Metadata, "Books": scripture.Books, "Chapters": chapters, "ChaptersPerFile": chaptersPerFile, "Passages": scripture.Passages,
	}))
	var html bytes.Buffer
	check(tpl.Execute(&html, map[string]any{
		"Year": *y, "End": *end, "Regions": regions, "RegionID": *id, "Diocese": p.Name,
		"License": string(license) + "\n" + string(files["fonts/literata-OFL.txt"]) + "\n" + string(files["fonts/inter-OFL.txt"]),
	}))
	files["index.html"] = html.Bytes()
	check(files.publish())
	fmt.Println(len(days), "days exported to dist/ and cloudflare.zip")
}
