package eastern

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResumeAcrossMonths(t *testing.T) {
	dir := t.TempDir()
	days := map[string]Day{
		"2026-12-31": {Commemorations: []string{"First"}, Lives: map[string][]string{"First": {"December/18-01.htm"}}},
		"2027-01-01": {Commemorations: []string{"Second"}, Readings: []Reading{{Reference: "Luke 18:18-27"}}},
	}
	for _, month := range []string{"2026-12", "2027-01"} {
		if err := SaveMonth(dir, month, days); err != nil {
			t.Fatal(err)
		}
	}
	got, err := LoadDays(dir)
	if err != nil || !reflect.DeepEqual(got, days) {
		t.Fatalf("round trip: %v %v", got, err)
	}
	got["2027-01-02"] = Day{Commemorations: []string{"Third"}}
	if err := SaveMonth(dir, "2027-01", got); err != nil {
		t.Fatal(err)
	}
	restored, err := LoadDays(dir)
	if err != nil || !reflect.DeepEqual(restored, got) {
		t.Fatalf("resume: %v %v", restored, err)
	}
	if err := os.Rename(filepath.Join(dir, "2027-01.json"), filepath.Join(dir, "2027-02.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDays(dir); err == nil {
		t.Fatal("accepted dates under the wrong month")
	}
}
