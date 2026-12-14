package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Forms are search terms from a specific Wikidata revision. They may be
// ambiguous and are intentionally excluded from automatic identity matching.
type Authority struct {
	LCHeading string            `json:",omitempty"`
	Wikidata  string            `json:",omitempty"`
	Revision  int64             `json:",omitempty"`
	LCCN      string            `json:",omitempty"`
	Forms     map[string]string `json:",omitempty"`
}

var nameControlNumber = regexp.MustCompile(`^n[bors]?([0-9]{8}|[0-9]{10})$`)

const holyTrinityLives = "https://www.holytrinityorthodox.com/calendar/los/"

func (c SaintCatalogue) validateAuthorities() error {
	owners := map[string]string{}
	for id, p := range c.People {
		if !validKind(p.Kind) || (p.LCHeading != "" && p.LCCN == "") {
			return fmt.Errorf("invalid kind or LC heading for %s", id)
		}
		if p.Wikidata == "" {
			if p.LCCN != "" && p.LCHeading == "" {
				return fmt.Errorf("missing LC heading for %s", id)
			}
			if p.Revision != 0 || len(p.Forms) > 0 {
				return fmt.Errorf("missing Wikidata source for %s", id)
			}
		} else if !wikidataID.MatchString(p.Wikidata) || p.Revision <= 0 || p.Entry {
			return fmt.Errorf("invalid or unreviewed authority %s for %s", p.Wikidata, id)
		}
		if p.LCCN != "" && (!nameControlNumber.MatchString(p.LCCN) || p.Entry) {
			return fmt.Errorf("invalid LC name authority identifier %q for %s", p.LCCN, id)
		}
		for lang, name := range p.Forms {
			if (lang != "en" && lang != "sr") || strings.TrimSpace(name) == "" {
				return fmt.Errorf("invalid name form %q for %s", lang, id)
			}
		}
		for _, key := range []string{p.Wikidata, p.LCCN} {
			if key == "" {
				continue
			}
			if other, ok := owners[key]; ok {
				return fmt.Errorf("authority %s belongs to both %s and %s", key, other, id)
			}
			owners[key] = id
		}
	}
	for old, id := range c.Redirects {
		if !entityID.MatchString(old) || c.People[old] != nil || c.People[id] == nil {
			return fmt.Errorf("invalid saint redirect %s to %s", old, id)
		}
	}
	for path, ids := range c.LifeSubjects {
		if !linkedLife.MatchString(path) || len(ids) == 0 {
			return fmt.Errorf("invalid citation %q", path)
		}
		for j, id := range ids {
			if slices.Contains(ids[:j], id) {
				return fmt.Errorf("repeated subject %s of %s", id, path)
			}
			if c.People[id] == nil {
				return fmt.Errorf("unknown subject %s of %s", id, path)
			}
		}
	}
	return nil
}

func validateHeading(label string) error {
	if fixed, heading, scoped := strings.Cut(label, "|"); scoped {
		if _, err := time.Parse("01-02", fixed); err != nil || !fixedKey.MatchString(fixed) || strings.Contains(heading, "|") {
			return fmt.Errorf("invalid date scope in %q", label)
		}
		label = heading
	}
	if keyLabel(label) == "" {
		return fmt.Errorf("empty authority heading")
	}
	return nil
}

// A citation on a shared line is evidence about the line. Only a reviewed
// assignment can narrow it to individual members of the group.
func (c SaintCatalogue) citationSubjects(path string, ids []string) ([]string, error) {
	if !linkedLife.MatchString(path) {
		return nil, fmt.Errorf("invalid life path %q", path)
	}
	if assigned, ok := c.LifeSubjects[path]; ok {
		for _, id := range assigned {
			if !slices.Contains(ids, id) {
				return nil, fmt.Errorf("citation %s does not name %s", path, id)
			}
		}
		return assigned, nil
	}
	if len(ids) == 1 {
		return ids, nil
	}
	return nil, nil
}

type attestation struct {
	date, fixed, source, label string
	ids, paths                 []string
}

// Suggestions never drive the calendar. Even a perfect name match can be a
// namesake. Compare distinctive words only within the same commemoration day.
func nameWords(label string) []string {
	var result []string
	for _, word := range strings.FieldsFunc(strings.ToLower(label), func(r rune) bool { return !unicode.IsLetter(r) }) {
		switch word {
		case "venerable", "holy", "saint", "martyr", "martyrs", "hieromartyr", "hieromartyrs", "bishop", "archbishop", "priest", "apostle", "great", "virgin", "confessor", "wonderworker", "righteous", "prophet", "blessed", "свети", "света", "мученик", "преподобни", "преподобна", "светог":
			continue
		}
		if len([]rune(word)) >= 4 {
			result = append(result, word)
		}
	}
	return result
}

func (dir *SaintDirectory) suggestions(row attestation) []string {
	words := nameWords(row.label)
	var candidates []string
	for _, ids := range dir.Dates[row.date] {
		for _, id := range ids {
			p := dir.People[id]
			if p.Entry || slices.Contains(row.ids, id) || slices.Contains(candidates, id) {
				continue
			}
			names := []string{p.Name, p.Forms["sr"], p.Forms["en"]}
			for _, name := range append(names, p.Aliases...) {
				tokens := nameWords(name)
				if len(tokens) > 0 && slices.Contains(words, tokens[0]) {
					candidates = append(candidates, id)
					break
				}
			}
		}
	}
	slices.Sort(candidates)
	return candidates
}

// A parenthetical year can denote many things, including a transfer or a
// different edition's date of repose. Report disagreement without deciding it.
var citedYear = regexp.MustCompile(`[(]([0-9]{3,4})[)]`)

func (dir *SaintDirectory) differingYears() map[string][]string {
	years := map[string][]string{}
	for _, row := range dir.attestations {
		if len(row.ids) != 1 {
			continue
		}
		matches := citedYear.FindAllStringSubmatch(row.label, 2)
		if len(matches) != 1 {
			continue
		}
		id, year := row.ids[0], matches[0][1]
		if !slices.Contains(years[id], year) {
			years[id] = append(years[id], year)
		}
	}
	for id, values := range years {
		if len(values) < 2 {
			delete(years, id)
		} else {
			slices.Sort(values)
		}
	}
	return years
}

// The review file is generated only on request. Preserve the source's entire
// heading and distinguish its links from the rights to any local biography.
func (dir *SaintDirectory) writeAuthorities(w io.Writer) error {
	out := csv.NewWriter(w)
	years := dir.differingYears()
	if err := out.Write([]string{"date", "julian", "source", "heading", "local_uri", "preferred_name", "status", "differing_years", "candidate_ids", "wikidata", "name_authority", "evidence", "source_line_citations", "assigned_citations", "local_lives", "media", "kind", "distinct_ids", "uncertain_ids", "review_note", "wikidata_review", "lc_review", "lc_heading", "review_date"}); err != nil {
		return err
	}
	for _, row := range dir.attestations {
		var refs []string
		for _, path := range row.paths {
			if !slices.Contains(refs, holyTrinityLives+path) {
				refs = append(refs, holyTrinityLives+path)
			}
		}
		for _, id := range row.ids {
			p := dir.People[id]
			var assigned []string
			for _, ref := range refs {
				if slices.Contains(p.References, ref) {
					assigned = append(assigned, ref)
				}
			}
			review := dir.reviews[id]
			if review.Fixed != "" && review.Fixed != row.fixed {
				review = AuthorityReview{}
			}
			kind := p.Kind
			if kind == "" {
				kind = "person"
				if p.Entry {
					kind = "unresolved"
				}
			}
			if review.Kind != "" {
				kind = review.Kind
			}
			state := "local"
			var q, lc, evidence, candidates string
			if p.Entry {
				state = "review"
				suggestions := dir.suggestions(row)
				if review.Fixed == row.fixed {
					suggestions = slices.DeleteFunc(suggestions, func(key string) bool {
						return slices.Contains(review.Distinct, key) || slices.Contains(review.Held, key)
					})
				}
				candidates = strings.Join(suggestions, " ")
			}
			if p.Wikidata != "" {
				state = "identified"
				q = "https://www.wikidata.org/entity/" + p.Wikidata
				evidence = "https://www.wikidata.org/wiki/Special:PermanentLink/" + strconv.FormatInt(p.Revision, 10)
			}
			if p.LCCN != "" {
				state = "identified"
				lc = "https://id.loc.gov/authorities/names/" + p.LCCN
			}
			wdState, lcState := review.Wikidata, review.LC
			if q != "" {
				wdState = "linked"
			}
			if p.LCHeading != "" {
				lcState = "heading checked"
			} else if lc != "" {
				lcState = "via Wikidata"
			}
			if err := out.Write([]string{row.date, row.fixed, row.source, row.label, p.URI, p.Name, state, strings.Join(years[id], " "), candidates, q, lc, evidence, strings.Join(refs, " "), strings.Join(assigned, " "), strings.Join(p.Lives, " "), strings.Join(p.Media, " "), kind, strings.Join(review.Distinct, " "), strings.Join(review.Held, " "), review.Note, wdState, lcState, p.LCHeading, review.Date}); err != nil {
				return err
			}
		}
	}
	out.Flush()
	return out.Error()
}

// A comparison applies to a particular source identity and Julian day.
// Future suggestions remain visible. These decisions never create a link.
type AuthorityReview struct {
	Fixed, Date, Kind, Note string
	Distinct, Held          []string
	Wikidata, LC            string
}

func validKind(kind string) bool {
	switch kind {
	case "", "person", "collective", "feast", "icon", "observance", "rubric", "unresolved":
		return true
	}
	return false
}
func (dir *SaintDirectory) validateReviews() error {
	for id, r := range dir.reviews {
		_, dateErr := time.Parse(time.DateOnly, r.Date)
		if !entityID.MatchString(id) || !validKind(r.Kind) || dateErr != nil || strings.TrimSpace(r.Note) == "" {
			return fmt.Errorf("invalid review for %s", id)
		}
		if len(r.Distinct)+len(r.Held) > 0 {
			if _, err := time.Parse("01-02", r.Fixed); err != nil && r.Fixed != "02-29" {
				return fmt.Errorf("invalid comparison date for %s", id)
			}
		}
		seen := map[string]bool{id: true}
		for _, keys := range [][]string{r.Distinct, r.Held} {
			for _, other := range keys {
				if seen[other] || dir.People[other] == nil {
					return fmt.Errorf("invalid comparison for %s and %s", id, other)
				}
				seen[other] = true
			}
		}
		for _, state := range []string{r.LC, r.Wikidata} {
			switch state {
			case "", "ambiguous", "rejected", "no match":
			default:
				return fmt.Errorf("invalid external review for %s", id)
			}
		}
	}
	return nil
}
