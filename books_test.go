package main

import (
	"maps"
	"testing"
)

func TestProfileOffices(t *testing.T) {
	var lib OfficeLibrary
	load("data/books.json", &lib)
	var profiles map[string]Profile
	load("data/calendar/profiles.json", &profiles)
	if err := lib.validate(profiles); err != nil {
		t.Fatal(err)
	}

	// A second home rule can select a different office for the same day.
	lib.Rules["other"] = maps.Clone(lib.Rules["serbian-home"])
	lib.Rules["other"]["bright"] = "tikhon/morning"
	profiles["other"] = Profile{PrayerRule: "other", CalendarType: "Julian"}
	if err := lib.validate(profiles); err != nil {
		t.Fatal(err)
	}
	d := Day{Offset: 1, Cycle: "Pentecostarion"}
	key := prayerKey(d, false)
	for id, want := range map[string]string{"other": "tikhon/morning", "canada": "horologion/paschal-hours"} {
		r, err := region(id, profiles[id], 2026)
		if err != nil {
			t.Fatal(err)
		}
		if ref := lib.Rules[r.PrayerRule][key]; ref != want || lib.section(ref) == nil {
			t.Fatalf("%s selected %s", id, ref)
		}
	}
	lib.Rules["other"]["bright"] = "horologion/unknown"
	if lib.validate(profiles) == nil {
		t.Fatal("missing office accepted")
	}
}
