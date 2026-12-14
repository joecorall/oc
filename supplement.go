package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type Passage struct {
	En             []VerseRef
	Sr             []VerseRef `json:",omitempty"`
	El             []VerseRef `json:",omitempty"`
	Reference      string     `json:",omitempty"`
	GreekReference string     `json:",omitempty"`
}

var compNumber = regexp.MustCompile(`Composite (\d+) -`)

// Use the verse numbers actually present in this edition. Show every
// different target beside the calendar's appointment in the reader.
var septuagintRefs = map[string]string{
	"Jeremiah 31:31-34":                                 "Jeremiah 38:31-34",
	"Genesis 5:32-6:8":                                  "Genesis 6:1-8",
	"Proverbs 3:34-4:22":                                "Proverbs 3:34-4:6,8-22",
	"Proverbs 15:20-16:9 (LXX)":                         "Proverbs 15:20-29,32-33,16:2,5",
	"Proverbs 12:23-13:9 (LXX)":                         "Proverbs 12:23-28,13:1-5,7-9",
	"Proverbs 21:3-21":                                  "Proverbs 21:3-4,6-21",
	"Proverbs 23:15-24:5":                               "Proverbs 23:15-22,23:24-24:5",
	"Daniel 3:1-23; Song of the Three 1-66 with verses": "Daniel 3:1-23; Song of the Three 1:1-66",
	"Jeremiah (Baruch 3:35-4:4)":                        "Baruch 3:35-4:4",
	"Ezekiel 1:21-28 (-2:1 LXX)":                        "Ezekiel 1:21-2:1",
	"Ezekiel 1:1-20":                                    "Ezekiel 1:1-13,15-20",
}

type Scripture struct {
	Metadata map[string]Edition
	Books    map[string]string
	Editions map[string]bible
	Passages map[string]Passage
}

func passages(days []Day, extra ...string) (*Scripture, error) {
	all := map[string]bible{}
	lib := &Scripture{Metadata: editionInfo(), Books: map[string]string{}, Editions: all, Passages: map[string]Passage{}}
	for _, edition := range []string{"eng-web", "eng-lxx2012", "srp1868", "grcbyz"} {
		var text bible
		load("data/"+edition+".json", &text)
		all[edition] = text
		if m := lib.Metadata[edition]; m.Title == "" || m.Rights == "" || m.Source == "" || m.Notice == "" || len(m.SHA256) != 64 {
			return nil, fmt.Errorf("missing provenance for %s", edition)
		}
	}
	for name, code := range codes {
		if name != "Matt" {
			lib.Books[code] = name
		}
	}
	var parallels map[string]string
	load("data/parallels.json", &parallels)
	resolve := func(ref string) error {
		p := Passage{}
		m := reference.FindStringSubmatch(strings.Split(ref, ";")[0])
		if m != nil && slices.Contains(ntBooks, codes[m[1]]) {
			target := ref
			if ref == "Romans 14:19-23, 16:25-27" {
				target = "Romans 14:19-26"
				p.Reference = target
			}
			p.En = all["eng-web"].passage(target)
			p.Sr = all["srp1868"].passage(ref)
			switch ref {
			case "2 Corinthians 13:3-14":
				target = "2 Corinthians 13:3-13"
			case "Mark 7:14-24":
				target = "Mark 7:14-15,17-24"
			case "Mark 7:5-16":
				target = "Mark 7:5-15"
			}
			if target != ref {
				p.GreekReference = target
			}
			p.El = all["grcbyz"].passage(target)
			if len(p.El) == 0 || len(p.Sr) == 0 {
				return fmt.Errorf("missing Greek or Serbian scripture %q", ref)
			}
		} else {
			target := strings.TrimSuffix(ref, " (LXX)")
			if m := compNumber.FindStringSubmatch(ref); m != nil {
				target = parallels[m[1]]
			} else if s := septuagintRefs[ref]; s != "" {
				target = s
			}
			if target != ref {
				p.Reference = target
			}
			pieces := strings.Split(target, "; ")
			if len(pieces) > 1 && hasBook(pieces[1]) {
				for _, piece := range pieces {
					lines := all["eng-lxx2012"].passage(piece)
					if len(lines) == 0 {
						return fmt.Errorf("missing Septuagint passage %q in %q", piece, ref)
					}
					p.En = append(p.En, VerseRef{Book: piece})
					p.En = append(p.En, lines...)
				}
			} else {
				p.En = all["eng-lxx2012"].passage(target)
			}
		}
		if len(p.En) == 0 {
			return fmt.Errorf("missing English scripture %q", ref)
		}
		lib.Passages[ref] = p
		return nil
	}
	// Core appointments must resolve. Preserve new diocesan citations verbatim
	// when they contain liturgical headings, partial verses or other notation.
	for ref := range references(days) {
		if err := resolve(ref); err != nil {
			return nil, err
		}
	}
	for _, ref := range extra {
		if _, ok := lib.Passages[ref]; !ok {
			_ = resolve(ref)
		}
	}
	return lib, nil
}
