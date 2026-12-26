package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/joecorall/oc/internal/eastern"
)

func TestPublicationCoverage(t *testing.T) {
	var profiles map[string]Profile
	var lib Library
	var book Prologue

	load("data/calendar/profiles.json", &profiles)
	load("data/services.json", &lib)
	load("data/saints/prologue.json", &book)

	p, e := book.index()
	if e != nil {
		t.Fatal(e)
	}
	offices, e := officeLibrary(profiles)
	if e != nil {
		t.Fatal(e)
	}
	rules := offices.Rules[profiles["eastern-america"].PrayerRule]
	var all []Day
	for y := 2026; y <= 2035; y++ {
		base, e := buildYear(y, profiles["eastern-america"], lib)
		if e != nil {
			t.Fatal(e)
		}
		east, e := region("eastern-america", profiles["eastern-america"], y)
		if e != nil {
			t.Fatal(e)
		}
		if written(east.Annual[pascha(y).Format("2006-01-02")].Headline) != "PASCHA" {
			t.Fatal("Pascha disagrees", y)
		}
		for _, d := range base {
			if len(p[d.Fixed].Lives) == 0 || len(offices.section(rules[d.Morning]).Text) == 0 || len(offices.section(rules[d.Evening]).Text) == 0 {
				t.Fatal(d.Date)
			}
			if d.Projected != (y > 2027) {
				t.Fatal("unexpected projection", d.Date)
			}
			if d.Orthocal.Month == 2 && d.Orthocal.Day == 29 && d.Fixed != "02-29" {
				t.Fatal(d.Date)
			}
			if d.Date == "2027-12-19" && (len(d.General) != 4 || d.General[1].Display != "Luke 12:16-21") {
				t.Fatal(d.General)
			}
			if d.Date == "2026-11-29" && d.General[0].Display != "Ephesians 5:9-19" {
				t.Fatal("parish observation leaked into default calendar")
			}
		}
		all = append(all, base...)
	}
	if len(all) != 3652 {
		t.Fatal(len(all))
	}
	icons, err := feastIcons(planner(2026, 2035))
	if err != nil {
		t.Fatal(err)
	}
	daily, err := eastern.LoadDays(eastern.DailyDir)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := saintDirectory(all, p, daily, icons)
	if err != nil {
		t.Fatal(err)
	}
	checkOrthocalStories(t, all, dir)
	var family map[string]string
	load("data/saints/family.json", &family)
	for key := range family {
		if person := dir.People[key]; person == nil || len(person.Media) == 0 {
			t.Errorf("missing family archive portrait for %s", key)
		}
	}
	for key, person := range dir.People {
		for _, image := range person.Media {
			art := icons.Icons[image]
			if art == nil || !slices.Contains(art.Subjects, key) {
				t.Fatalf("missing artwork link between %s and %s", key, image)
			}
			if art.Feast != "" {
				continue
			}
			for _, id := range person.Lives {
				if !slices.Contains(art.Lives, id) || !slices.Contains(dir.Lives[id].Media, image) {
					t.Errorf("missing artwork link between %s and %s", id, image)
				}
			}
		}
	}
	// Multiple sources can name the same person. Distinct namesakes
	// commemorated together need enough detail to tell them apart.
	for date, entries := range dir.Dates {
		names := map[string]string{}
		for _, ids := range entries {
			for _, id := range ids {
				name := keyLabel(dir.People[id].Name)
				if prev := names[name]; prev != "" && prev != id {
					t.Fatalf("%s: duplicate display name %q (%s, %s)", date, name, prev, id)
				}
				names[name] = id
			}
		}
	}
	library, err := passages(all)
	if err != nil {
		t.Fatal(err)
	}
	for ref, v := range library.Passages {
		if len(v.En) == 0 {
			t.Fatal("unavailable offline", ref)
		}
		if strings.Contains(ref, "Composite") && v.Reference == "" {
			t.Fatal("no parallel passage metadata", ref)
		}
	}
}
func TestRegions(t *testing.T) {
	var profiles map[string]Profile
	load("data/calendar/profiles.json", &profiles)
	for id, date := range map[string]string{"midwestern-america": "2026-07-18", "western-america": "2026-11-29", "canada": "2026-06-07"} {
		p := profiles[id]
		r, e := region(id, p, 2026)
		if e != nil {
			t.Fatal(e)
		}
		if len(r.Annual) != 0 || r.Events[date].Source == "" {
			t.Fatal(id)
		}
		days := []Day{{Date: date}, {Date: "2026-12-12"}}
		if e = applyRegion(days, p, r, ""); e != nil {
			t.Fatal(e)
		}
		if days[0].Event.Title == "" || days[1].Fasting != nil || days[1].Source != "" {
			t.Fatal(id)
		}
	}
}
func TestPrayerSeasons(t *testing.T) {
	for _, v := range []struct {
		n      int
		am, pm string
	}{
		{0, "bright", "bright"}, {6, "bright", "bright"},
		{7, "pascha-morning-prayers", "pascha-before-sleep"},
		{39, "pascha-morning-prayers", "ascension-before-sleep"},
		{40, "ascension-morning-prayers", "ascension-before-sleep"},
		{49, "ascension-morning-prayers", "before-sleep"}, {50, "morning-prayers", "before-sleep"}} {
		d := Day{Cycle: "Pentecostarion", Offset: v.n}
		if prayerKey(d, false) != v.am || prayerKey(d, true) != v.pm {
			t.Fatal(v)
		}
	}
}
func TestPlanner(t *testing.T) {
	n := 0
	for _, f := range feasts(2040) {
		if f.Date == "2040-05-06" {
			n++
		}
	}
	if n != 2 {
		t.Fatal("lost a coincidence")
	}
	for _, f := range feasts(2100) {
		if f.Name == "Annunciation" && f.Date != "2100-04-08" {
			t.Fatal(f)
		}
	}
}

func TestFeastIcons(t *testing.T) {
	years := planner(2026, 2035)
	icons, err := feastIcons(years)
	if err != nil {
		t.Fatal(err)
	}
	for y, feasts := range years {
		seen := map[string]bool{}
		for _, f := range feasts {
			icon := icons.Icons[icons.Feasts[f.Name]]
			if seen[f.Name] || icon.Image != "icons/"+icon.File || len(icon.webp) == 0 {
				t.Fatal(f)
			}
			seen[f.Name] = true
		}
		if len(seen) != len(icons.Feasts) {
			t.Errorf("planner and icons disagree in %d", y)
		}
	}
	expected := map[string]string{
		"2026-01-07": "christmas", "2026-01-19": "theophany", "2026-01-27": "sava",
		"2026-02-15": "meeting", "2026-04-05": "palms", "2026-04-07": "annunciation",
		"2026-04-12": "pascha", "2026-05-21": "ascension", "2026-05-31": "pentecost",
		"2026-06-28": "lazar", "2026-08-19": "transfiguration", "2026-08-28": "dormition",
		"2026-09-21": "mary-birth", "2026-09-27": "cross", "2026-12-04": "entrance",
		"2027-05-02": "pascha", "2100-12-05": "entrance",
	}
	for _, year := range years {
		for _, f := range year {
			if want := expected[f.Date]; want != "" && icons.Icons[icons.Feasts[f.Name]].File == want+".webp" {
				delete(expected, f.Date)
			}
		}
	}
	if len(expected) > 0 {
		t.Errorf("missing expected icons %v", expected)
	}
}

func TestScriptureEditions(t *testing.T) {
	refs := []string{"Luke 18:18-27", "Genesis 5:32-6:8", "Jeremiah 31:31-34", "Mark 7:14-24", "Romans 14:19-23, 16:25-27", "Acts 8:26-39", "Luke 17:26-37", "Acts 15:5-34", "Isaiah 7:10-16; 8:1-4, 9-10"}
	d := Day{}
	for _, ref := range refs {
		d.General = append(d.General, Lesson{Display: ref})
	}
	lib, err := passages([]Day{d})
	if err != nil {
		t.Fatal(err)
	}
	m := lib.Passages
	luke := m[refs[0]]
	if len(luke.En) != 10 || len(luke.Sr) != 10 || len(luke.El) != 10 || !strings.Contains(lib.Editions["srp1868"].verse(luke.Sr[0]), "кнез") || !strings.Contains(lib.Editions["grcbyz"].verse(luke.El[0]), "ἄρχων") {
		t.Fatal("missing parallel text")
	}
	if !strings.Contains(lib.Editions["eng-lxx2012"].verse(m[refs[1]].En[0]), "Noe was five hundred") || !strings.Contains(lib.Editions["eng-lxx2012"].verse(m[refs[2]].En[0]), "new covenant") || m[refs[2]].Reference != "Jeremiah 38:31-34" {
		t.Fatal("incorrect LXX numbering")
	}
	if len(m[refs[3]].El) != 10 || m[refs[3]].GreekReference == "" {
		t.Fatal("Mark variant")
	}
	r := m[refs[4]]
	if r.En[7] != (VerseRef{"ROM", 14, 26}) || r.El[7] != r.En[7] || r.Sr[7] != (VerseRef{"ROM", 16, 27}) {
		t.Fatal("Romans doxology")
	}
	for _, ref := range refs[5:8] {
		found := false
		for _, v := range m[ref].En {
			if strings.HasPrefix(lib.Editions["eng-web"].verse(v), "† ") {
				found = true
			}
		}
		if !found {
			t.Error("missing WEB variant note", ref)
		}
	}
	if len(m[refs[8]].En) != 13 {
		t.Fatal("same book continuation")
	}
}
