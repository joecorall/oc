package main

import (
	"strings"
	"testing"
	"time"
)

func TestLongSynaxis(t *testing.T) {
	date := time.Date(2027, 10, 11, 0, 0, 0, 0, time.UTC)
	page := func(names string) []byte {
		return []byte(`Monday October 11, 2027 / September 28, 2027
<span class="normaltext"><img src="/jcal_img/1.gif"><a href="https://www.holytrinityorthodox.com/calendar/los/September/28-01.htm">Synaxis</a>: ` +
			names + `<br>Prophet Baruch<br></span><p class="pscriptureheader">Readings</p>
<span class="normaltext">Luke 1:1-4<br></span>`)
	}
	names := strings.Repeat("Anthony the Founder (1073) - ", 80) + "Tito the Hieromonk (1190)."
	d, err := parse(date, page(names))
	if err != nil {
		t.Fatal(err)
	}
	label := "Synaxis: " + names
	if len(d.Commemorations) != 2 || d.Commemorations[0] != label || d.Commemorations[1] != "Prophet Baruch" ||
		len(d.Lives[label]) != 1 || d.Lives[label][0] != "September/28-01.htm" || len(d.Readings) != 1 {
		t.Fatal("lost part of the synaxis, its reference, or the following entries")
	}
	for _, bad := range []string{"invalid �", strings.Repeat("x", maxHeadingBytes+1)} {
		if _, err := parse(date, page(bad)); err == nil {
			t.Error("accepted malformed heading")
		}
	}
}

func TestParse(t *testing.T) {
	date := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	page := []byte(`<span>Monday December 14, 2026 / December 1, 2026</span>
 <span class="normaltext"><img src="/calendar/jcal_img/1.gif">Prophet <a href="http://www.holytrinityorthodox.com/calendar/los/December/01-01.htm">Nahum</a><br>
 <span>Righteous Philaret</span><br></span>
 <p class="pscriptureheader">Readings</p>
 <span class="normaltext"><a class="main" href="http://www.holytrinityorthodox.com/calendar/reading/2/a190.htm">Hebrews 3:5-11, 17-19</a> Apostle<br>
 <a href="http://www.holytrinityorthodox.com/calendar/reading/2/f070.htm">Luke 19:37-44</a><br></span>`)
	d, err := parse(date, page)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Commemorations) != 2 || d.Lives["Prophet Nahum"][0] != "December/01-01.htm" || len(d.Readings) != 2 || d.Readings[0].Reference != "Hebrews 3:5-11, 17-19" || d.Readings[0].Service != "Apostle" || d.Readings[1].Source != "reading/2/f070.htm" {
		t.Fatal(d)
	}
	if _, err := parse(date.AddDate(0, 0, 1), page); err == nil {
		t.Fatal("wrong day accepted")
	}
	if _, err := parse(date, []byte("maintenance")); err == nil {
		t.Fatal("non-calendar page accepted")
	}
}

func TestLifeCitationHost(t *testing.T) {
	page := `<a class="main" href="https://holytrinityorthodox.com/calendar/los/December/04-03.htm">St. Gennadius</a>
<a href="https://other.invalid/calendar/los/December/01.htm">Other</a>
<a href="https://holytrinityorthodox.com.other.invalid/calendar/los/December/02.htm">Other</a>
<a href="https://holytrinityorthodox.com/calendar/los/../bad.htm">Invalid</a>
<img src="https://holytrinityorthodox.com/calendar/los/December/03.htm">`
	found := lifeRef.FindAllStringSubmatch(page, -1)
	if len(found) != 1 || found[0][1] != "December/04-03.htm" {
		t.Fatalf("unexpected citations %v", found)
	}
}

func TestDailyFastException(t *testing.T) {
	date := time.Date(2027, 4, 30, 0, 0, 0, 0, time.UTC)
	for header, want := range map[string]string{
		"Great Lent. By Monastic Charter - Full abstention from food": "Great Lent. By Monastic Charter - Full abstention from food",
		"Great Lent. Caviar Allowed":                                  "Great Lent. Caviar Allowed",
		"Great Lent. Food with Oil":                                   "",
		"":                                                            "",
	} {
		page := `Friday April 30, 2027 / April 17, 2027
		<span class="headerfast"> ` + header + `</span>
		<span class="normaltext"><img src="/jcal_img/1.gif">Commemoration</span>
		<p class="pscriptureheader">Readings</p>`
		day, err := parse(date, []byte(page))
		if err != nil || day.FastException != want {
			t.Errorf("header %q: got %+v, %v", header, day, err)
		}
	}
}
