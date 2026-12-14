package main

import (
	"encoding/csv"
	"io"
	"slices"
	"strings"
)

func written(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Compare each published reference against all Orthocal appointments for
// that day. Exact containment avoids guessing which feast takes precedence.
func audit(w io.Writer, days []Day) error {
	c := csv.NewWriter(w)
	if e := c.Write([]string{"Date", "Julian MM-DD", "Diocesan headline", "Diocesan fast", "Serbian fast", "Orthocal season", "Orthocal exception", "Serbian commemorations", "Parish", "Serbian Sunday", "Orthocal Epistles", "Orthocal Gospels", "Absent from Orthocal", "Diocese URL", "Serbian URL", "Orthocal URL"}); e != nil {
		return e
	}
	for _, d := range days {
		var ep, goRefs, missing, parish, sunday []string
		for _, l := range d.Orthocal.Readings {
			switch l.Source {
			case "Gospel":
				goRefs = append(goRefs, l.Display)
			case "Epistle":
				ep = append(ep, l.Display)
			}
		}
		for _, r := range d.Readings {
			refs := r.Epistle + " / " + r.Gospel
			if r.Scope == "parish" {
				parish = append(parish, refs)
			} else {
				sunday = append(sunday, refs)
			}
			if !slices.Contains(ep, r.Epistle) {
				missing = append(missing, r.Scope+" "+r.Epistle)
			}
			if !slices.Contains(goRefs, r.Gospel) {
				missing = append(missing, r.Scope+" "+r.Gospel)
			}
		}
		join := func(a []string) string { return strings.Join(a, "; ") }
		if e := c.Write([]string{d.Date, d.Fixed, written(d.Headline), written(d.Fasting), d.Serbian.Fast, d.Orthocal.Fast, d.Orthocal.Exception, d.Serbian.Commemorations, join(parish), join(sunday), join(ep), join(goRefs), join(missing), d.Source, d.Serbian.Source, d.OrthocalURL}); e != nil {
			return e
		}
	}
	c.Flush()
	return c.Error()
}
