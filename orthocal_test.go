package main

import (
	"slices"
	"strings"
	"testing"
)

func checkOrthocalStories(t *testing.T, days []Day, dir *SaintDirectory) {
	t.Helper()
	var count, civil, greek int
	for id, l := range dir.Lives {
		o := l.Orthocal
		if o == nil {
			continue
		}
		count++
		source := "Orthocal"
		if o.Tradition == "greek" {
			source = "OrthocalGreek"
			greek++
		}
		if o.Civil {
			civil++
		}
		if !strings.Contains(l.Source, orthocalRevision) || strings.TrimSpace(l.Text) == "" || strings.Contains(l.Text, "<p>") {
			t.Errorf("missing source or invalid story %s", id)
		}
		seen := 0
		for _, d := range days {
			date := d.Fixed
			if o.Civil {
				date = d.Date[5:]
			}
			if date != o.Date {
				continue
			}
			seen++
			for _, subject := range l.Subjects {
				p := dir.People[subject]
				if p.Kind == "rubric" || !slices.Contains(p.Lives, id) || !slices.Contains(dir.Dates[d.Date][source], subject) {
					t.Errorf("%s: %s missing for %s on %s", source, id, subject, d.Date)
				}
			}
		}
		if seen == 0 {
			t.Errorf("unreachable story %s", id)
		}
	}
	if count != 893 || civil != 20 || greek != 6 {
		t.Errorf("Orthocal snapshot: %d stories, %d civil, %d Greek", count, civil, greek)
	}
	const herman = "entry-186a0242136aa99f"
	l := dir.Lives["orthocal-5717"]
	if l == nil || !slices.Equal(l.Subjects, []string{herman}) || l.Orthocal.Date != "12-13" || l.Orthocal.Civil ||
		!slices.Contains(dir.Dates["2026-12-26"]["Orthocal"], herman) || len(paragraphBreak.Split(l.Text, -1)) != 11 ||
		!strings.Contains(l.Text, "Saint Peter was a young Aleut") || !strings.Contains(l.Text, "from this minute") ||
		!strings.HasSuffix(l.Text, "Saint Herman is also commemorated on December 12.") {
		t.Error("missing complete life of St Herman of Alaska on December 26")
	}
	if l := dir.Lives["orthocal-6007"]; l == nil || !l.Orthocal.Civil || l.Orthocal.Date != "08-09" || !slices.Equal(l.Subjects, []string{herman}) {
		t.Error("missing separate civil glorification of St Herman")
	}
}
