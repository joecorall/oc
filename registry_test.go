package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/joecorall/oc/internal/eastern"
)

func TestDirectory(t *testing.T) {
	var days []Day
	var records map[string]Witness
	load("data/calendar/readings/2026.json", &records)
	var book Prologue
	load("data/saints/prologue.json", &book)
	index, err := book.index()
	if err != nil {
		t.Fatal(err)
	}
	daily, err := eastern.LoadDays(eastern.DailyDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(daily) == 0 {
		// Minimal witness for the alias and provenance joins, independent of the live crawl.
		const name = "Righteous Philaret the Merciful of Amnia in Asia Minor (792)."
		daily = map[string]eastern.Day{"2026-12-14": {Commemorations: []string{name}, Lives: map[string][]string{name: {"December/01-02.htm"}}}}
	}
	for d, k := range map[string]string{"2026-12-14": "12-01", "2026-12-15": "12-02", "2026-05-09": "04-26", "2026-01-27": "01-14", "2026-05-10": "04-27", "2026-12-19": "12-06", "2026-06-03": "05-21"} {
		days = append(days, Day{Date: d, Fixed: k, Witness: records[d]})
	}
	icons, err := feastIcons(planner(2026, 2026))
	if err != nil {
		t.Fatal(err)
	}
	dir, err := saintDirectory(days, index, daily, icons)
	if err != nil {
		t.Fatal(err)
	}
	testDay := dir.Dates["2026-12-14"]
	shared := dir.Lives["ohrid-s-ced6e8c0d5d7-s-ecee4a4d4d17"]
	if !slices.Equal(shared.Media, []string{"constantine", "helena"}) ||
		icons.Icons["helena"].License != "https://creativecommons.org/licenses/by/3.0/" {
		t.Fatal("lost shared portraits or attribution")
	}
	for _, key := range []string{"entry-b33fb89f9a9ee1ae", "entry-e06df3ee8f516998"} {
		if !slices.Equal(dir.People[key].Media, []string{"icon-vladimir"}) {
			t.Errorf("missing shared Vladimir icon for %s", key)
		}
	}
	if !slices.Equal(dir.People["akathist-icon"].Media, []string{"icon-hilandar"}) {
		t.Fatal("lost image for a commemoration without a life")
	}
	for id, slug := range map[string]string{
		"s-ced6e8c0d5d7": "constantine-great-roman-emperor",
		"s-ecee4a4d4d17": "st-helena-elaine-colchester",
	} {
		if person := dir.People[id]; person == nil || person.Family != slug {
			t.Errorf("missing family link for %s", id)
		}
	}
	if len(testDay["Eastern"]) > 1 {
		if len(testDay["Eastern"]) != 13 || !slices.Contains(testDay["Eastern"], "ananias-persia") || !slices.Contains(testDay["Eastern"], "ananias-ephesus") {
			t.Fatal(testDay)
		}
		for _, source := range []string{"Eastern", "Orthocal", "Serbian", "Prologue"} {
			if !slices.Contains(testDay[source], "nahum") {
				t.Fatalf("lost Nahum in %s", source)
			}
		}
		for _, test := range []struct{ day, source string }{{"2026-12-14", "Eastern"}, {"2026-12-15", "Serbian"}, {"2026-05-09", "Prologue"}} {
			if !slices.Contains(dir.Dates[test.day][test.source], "joanikije-devic") {
				t.Fatal(test)
			}
		}
	}
	life := dir.Lives[dir.People["joanikije-devic"].Lives[0]]
	if life.Fixed != "04-26" || life.Text == "" {
		t.Fatal(life)
	}
	person := dir.People["philaret-amnia"]
	account := dir.Lives["ohrid-philaret-amnia"]
	icon := icons.Icons["philaret"]
	const linked = "https://www.holytrinityorthodox.com/calendar/los/December/01-02.htm"
	if person.URI != "#saint/philaret-amnia" || account.URI != "#life/ohrid-philaret-amnia" || icon.URI != "#media/philaret" ||
		!slices.Contains(person.Media, "philaret") || !slices.Contains(person.Lives, "ohrid-philaret-amnia") ||
		!slices.Contains(account.Media, "philaret") || !slices.Contains(icon.Lives, "ohrid-philaret-amnia") ||
		!strings.HasSuffix(account.Source, "/markdown/12/12-01.md") || !slices.Contains(person.References, linked) || !slices.Contains(account.References, linked) || icon.Source == linked {
		t.Fatal("Philaret's profile, biography, image or source did not resolve")
	}
	for _, key := range []string{"apostle-peter", "apostle-paul"} {
		if !slices.Contains(dir.People[key].Media, "apostles") || !slices.Contains(icons.Icons["apostles"].Subjects, key) {
			t.Fatal("lost subject of the shared icon", key)
		}
	}
	for id, l := range dir.Lives {
		if l.Text == "" || l.URI != "#life/"+id {
			t.Fatal("invalid biography", id)
		}
		for _, subject := range l.Subjects {
			if !slices.Contains(dir.People[subject].Lives, id) {
				t.Fatal("orphan subject", id, subject)
			}
		}
	}
	// Reorder the source and confirm the permanent reference still identifies the same text.
	slices.Reverse(index["12-01"].Lives)
	reordered, err := saintDirectory(days, index, daily, icons)
	if err != nil || reordered.Lives["ohrid-philaret-amnia"].Text != account.Text {
		t.Fatal("unstable life mapping", err)
	}
	for _, id := range []string{"ohrid-sava-serbia", "ohrid-sava-serbia-04-27", "ohrid-entry-156955dea30e419a"} {
		if !slices.Contains(dir.People["sava-serbia"].Lives, id) {
			t.Errorf("St. Sava is missing account %s", id)
		}
	}
	if len(dir.Dates["2026-12-19"]["Prologue"]) != 4 {
		t.Fatal("lost distinct saints named Nicholas")
	}
}

func TestVerseProvenance(t *testing.T) {
	lib, err := passages(nil, "Luke 18:18-27", "Luke 18:19-21", "Luke 17:26-37", "Matthew 26:2-20; John 13:3-17; Matt 26:21-39")
	if err != nil {
		t.Fatal(err)
	}
	for id, text := range lib.Editions {
		for book := range text {
			if lib.Books[book] == "" {
				t.Errorf("unmapped book %s/%s", id, book)
			}
		}
	}
	key := lib.Passages["Luke 18:18-27"].En[1]
	if key != (VerseRef{"LUK", 18, 19}) || key != lib.Passages["Luke 18:19-21"].En[0] {
		t.Fatal("two readings must refer to the same verse")
	}
	for _, id := range []string{"eng-web", "srp1868", "grcbyz"} {
		v, ok := lib.Lookup(id, key)
		if !ok || v.Text == "" || v.Edition.SHA256 == "" || v.Edition.Source == "" || v.Edition.Rights == "" || v.Translation != id {
			t.Fatal(v)
		}
	}
	if _, ok := lib.Lookup("eng-lxx2012", key); ok {
		t.Fatal("unexpected translation fallback")
	}
	if _, ok := lib.Lookup("grcbyz", VerseRef{"MRK", 7, 16}); ok {
		t.Fatal("unexpected variant substitution")
	}
	if v, ok := lib.Lookup("eng-web", VerseRef{"LUK", 17, 36}); !ok || !v.TextualNote {
		t.Fatal(v)
	}
	refs := lib.Passages["Matthew 26:2-20; John 13:3-17; Matt 26:21-39"].En
	if len(refs) != 53 || refs[19].Book != "JHN" || refs[34].Book != "MAT" {
		t.Fatal("lost multi-book order")
	}
}

func TestDecember17Identities(t *testing.T) {
	var records map[string]Witness
	load("data/calendar/readings/2026.json", &records)
	var book Prologue
	load("data/saints/prologue.json", &book)
	index, err := book.index()
	if err != nil {
		t.Fatal(err)
	}
	const date = "2026-12-17"
	const gennadius = "St. Gennadius, archbishop of Novgorod (1504)."
	const joint = "Great-martyr Barbara and Martyr Juliana at Heliapolis in Syria (306)."
	daily := map[string]eastern.Day{date: {
		Commemorations: []string{joint, "Venerable John Damascene (760).", gennadius, "Venerable John, bishop of Polybotum (716).", gennadius},
		Lives:          map[string][]string{gennadius: {"December/04-03.htm"}},
	}}
	days := []Day{{Date: date, Fixed: "12-04", Witness: records[date]}, {Date: "2026-02-22", Fixed: "02-09", Witness: records["2026-02-22"]}}
	icons, err := feastIcons(planner(2026, 2026))
	if err != nil {
		t.Fatal(err)
	}
	dir, err := saintDirectory(days, index, daily, icons)
	if err != nil {
		t.Fatal(err)
	}
	const barbara, john, gen = "s-09bf4ce1aa50", "s-ea8f4b28e440", "s-6d047da38a6a"
	for source, want := range map[string][]string{
		"Eastern":  {barbara, "juliana-heliopolis", john, gen, "john-polybotum"},
		"Prologue": {barbara, john, gen},
		"Orthocal": {"juliana-heliopolis", barbara, "alexander-khotovitsky", john, gen},
		"Serbian":  {barbara, john},
	} {
		if got := dir.Dates[date][source]; !slices.Equal(got, want) {
			t.Errorf("%s has %v, want %v", source, got, want)
		}
	}
	const ref = "https://www.holytrinityorthodox.com/calendar/los/December/04-03.htm"
	person := dir.People[gen]
	if !slices.Equal(person.Lives, []string{"ohrid-" + gen, "orthocal-6185"}) || !slices.Contains(person.References, ref) {
		t.Fatal("missing Gennadius or his diocesan reference")
	}
	life := dir.Lives["ohrid-"+gen]
	if life.Text == "" || !strings.Contains(life.Note, "1504") || !slices.Contains(life.References, ref) {
		t.Fatal("missing Gennadius biography or year discrepancy")
	}
	if dir.Redirects["entry-6e983fe0397688c9"] != gen || dir.Redirects[entryID(keyLabel(joint))] != "" {
		t.Fatal("expected only an unambiguous bookmark to redirect")
	}
	peters := dir.Dates["2026-02-22"]["Orthocal"]
	if !slices.Contains(peters, "s-436709920386") || !slices.ContainsFunc(peters, func(id string) bool {
		return strings.Contains(dir.People[id].Name, "Peter of Damascus, Hesychast")
	}) {
		t.Fatal("lost a distinct Peter of Damascus", peters)
	}
}
