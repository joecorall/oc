package main

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/joecorall/oc/internal/eastern"
)

// Subjects, texts, and reproductions are independently addressable.
// The fixed date and original heading identify an item in the source edition.
type Biography struct {
	URI, Heading, Text string
	Note               string            `json:",omitempty"`
	Source             string            `json:",omitempty"`
	Fixed              string            `json:",omitempty"`
	Orthocal           *orthocalOccasion `json:",omitempty"`
	Subjects           []string
	Media              []string `json:",omitempty"`
	References         []string `json:",omitempty"`
}

type Saint struct {
	URI, Name string
	Kind      string   `json:",omitempty"`
	Aliases   []string `json:",omitempty"`
	Authority
	Family     string   `json:",omitempty"`
	Media      []string `json:",omitempty"`
	Lives      []string `json:",omitempty"`
	References []string `json:",omitempty"`
	// Unreviewed source entries can represent groups or observances.
	Entry bool `json:",omitempty"`
}

type SaintCatalogue struct {
	People map[string]*Saint
	// Exact source labels, including labels that refer to multiple saints.
	Links        map[string][]string
	Redirects    map[string]string
	LifeSubjects map[string][]string
}

type SaintDirectory struct {
	Lives        map[string]*Biography
	People       map[string]*Saint
	Dates        map[string]map[string][]string
	attestations []attestation
	reviews      map[string]AuthorityReview
	Redirects    map[string]string `json:",omitempty"`
}

const prologueMarkdown = "https://github.com/ochrid-com/prologue-from-ochrid/blob/434951d54edff65b7b393b3297a634b316d48cab/markdown/"

var fixedKey = regexp.MustCompile(`^[0-9]{2}-[0-9]{2}$`)
var entityID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var linkedLife = regexp.MustCompile(`^[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+[.]html?$`)
var wikidataID = regexp.MustCompile(`^Q[1-9][0-9]*$`)
var monthPrefix = regexp.MustCompile(`^[А-ЯЉЊШЂЈЋ ]+\s*–\s*`)

func keyLabel(label string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimRight(label, ". ⵔ")), " "))
}

func entryID(key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("entry-%x", sum[:8])
}

func (catalog SaintCatalogue) index() (map[string][]string, error) {
	labels := map[string][]string{}
	if err := catalog.validateAuthorities(); err != nil {
		return nil, err
	}
	for id, p := range catalog.People {
		p.URI = "#saint/" + id
		if p.Name == "" || !entityID.MatchString(id) {
			return nil, fmt.Errorf("invalid saint name or id for %s", id)
		}
		for _, name := range p.Aliases {
			if keyLabel(name) == "" || strings.Contains(name, "|") {
				return nil, fmt.Errorf("invalid alias %q", name)
			}
			k := keyLabel(name)
			if ids := labels[k]; len(ids) > 0 && ids[0] != id {
				return nil, fmt.Errorf("ambiguous saint alias %q", name)
			}
			labels[k] = []string{id}
		}
	}
	for label, ids := range catalog.Links {
		if err := validateHeading(label); err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("empty identity link for %q", label)
		}
		for j, id := range ids {
			if slices.Contains(ids[:j], id) {
				return nil, fmt.Errorf("repeated identity %q for %q", id, label)
			}
			if catalog.People[id] == nil {
				return nil, fmt.Errorf("unresolved saint %q", id)
			}
		}
		k := keyLabel(label)
		if previous := labels[k]; previous != nil && !slices.Equal(previous, ids) {
			return nil, fmt.Errorf("ambiguous saint link %q", label)
		}
		labels[k] = ids
	}
	return labels, nil
}

func loadSaintCatalogue() SaintCatalogue {
	var c SaintCatalogue
	load("data/saints/people.json", &c.People)
	load("data/saints/links.json", &c.Links)
	load("data/saints/redirects.json", &c.Redirects)
	load("data/saints/life-subjects.json", &c.LifeSubjects)
	return c
}

func saintDirectory(days []Day, book map[string]PrologueDay, daily map[string]eastern.Day, media *Media) (*SaintDirectory, error) {
	catalog := loadSaintCatalogue()
	dir := &SaintDirectory{People: catalog.People, Dates: map[string]map[string][]string{}}
	labels, err := catalog.index()
	if err != nil {
		return nil, err
	}
	// Prefer scoped matches for homonyms. Unreviewed labels get repeatable
	// source IDs without guessing identities from first names or list positions.
	resolve := func(fixed, label string, knownOnly bool) []string {
		k := keyLabel(label)
		if ids := labels[fixed+"|"+k]; len(ids) > 0 {
			return ids
		}
		if ids := labels[k]; len(ids) > 0 {
			return ids
		}
		if knownOnly || k == "" {
			return nil
		}
		id := entryID(k)
		if dir.People[id] == nil {
			dir.People[id] = &Saint{URI: "#saint/" + id, Name: label, Entry: true}
		}
		return []string{id}
	}
	load("data/saints/biographies.json", &dir.Lives)
	stories, err := dir.addStories(days, resolve)
	if err != nil {
		return nil, err
	}
	fixedLives, err := dir.indexLives(book, media)
	if err != nil {
		return nil, err
	}
	for _, d := range days {
		entries := map[string][]string{}
		record := func(source, label string, ids, paths []string) {
			if len(ids) == 0 {
				return
			}
			dir.attestations = append(dir.attestations, attestation{d.Date, d.Fixed, source, label, ids, paths})
			for _, id := range ids {
				if !slices.Contains(entries[source], id) {
					entries[source] = append(entries[source], id)
				}
			}
		}
		for _, life := range fixedLives[d.Fixed] {
			record("Prologue", life.Heading, life.Subjects, nil)
		}
		add := func(source string, names []string, knownOnly bool) {
			for _, label := range names {
				label = strings.TrimSpace(label)
				record(source, label, resolve(d.Fixed, label, knownOnly), nil)
			}
		}
		add("Orthocal", d.Orthocal.Saints, false)
		add("Orthocal", d.Orthocal.Feasts, true)
		for _, date := range []string{d.Fixed, "civil-" + d.Date[5:]} {
			for _, life := range stories[date] {
				source := "Orthocal"
				if life.Orthocal.Tradition == "greek" {
					source = "OrthocalGreek"
				} else if slices.Contains(d.Orthocal.Saints, life.Heading) ||
					(slices.Contains(d.Orthocal.Feasts, life.Heading) && len(resolve(d.Fixed, life.Heading, true)) > 0) {
					continue // already recorded from the monthly calendar
				}
				record(source, life.Heading, life.Subjects, nil)
			}
		}
		add("Serbian", strings.Split(monthPrefix.ReplaceAllString(d.Serbian.Commemorations, ""), ";"), false)
		day := daily[d.Date]
		for _, label := range day.Commemorations {
			ids := resolve(d.Fixed, label, false)
			record("Eastern", label, ids, day.Lives[label])
			for _, path := range day.Lives[label] {
				subjects, err := catalog.citationSubjects(path, ids)
				if err != nil {
					return nil, err
				}
				link := holyTrinityLives + path
				for _, id := range subjects {
					p := dir.People[id]
					if !slices.Contains(p.References, link) {
						p.References = append(p.References, link)
					}
				}
			}
		}
		dir.Dates[d.Date] = entries
	}
	// Reviewed links use the stable saint ID, never a display name. A build
	// covering a single year may omit entries from other years.
	var family map[string]string
	load("data/saints/family.json", &family)
	for id, slug := range family {
		if !entityID.MatchString(id) || !entityID.MatchString(slug) {
			return nil, fmt.Errorf("invalid family tree link for %s", id)
		}
		if person := dir.People[id]; person != nil {
			person.Family = slug
		}
	}
	// Keep bookmarks for formerly unmatched entries. Never send a group,
	// an ambiguous label or a still-used entry to a different person.
	dir.Redirects = map[string]string{}
	for k, ids := range labels {
		if _, label, scoped := strings.Cut(k, "|"); scoped {
			k = label
		}
		old := entryID(k)
		if dir.People[old] != nil {
			continue
		}
		if prior, seen := dir.Redirects[old]; len(ids) != 1 || (seen && prior != ids[0]) {
			dir.Redirects[old] = ""
		} else {
			dir.Redirects[old] = ids[0]
		}
	}
	for old, target := range dir.Redirects {
		if target == "" {
			delete(dir.Redirects, old)
		}
	}
	for old, id := range catalog.Redirects {
		if dir.People[old] != nil || (dir.Redirects[old] != "" && dir.Redirects[old] != id) {
			return nil, fmt.Errorf("conflicting redirect %s", old)
		}
		dir.Redirects[old] = id
	}
	for _, p := range dir.People {
		slices.Sort(p.References)
	}
	return dir, nil
}

func (dir *SaintDirectory) indexLives(book map[string]PrologueDay, media *Media) (map[string][]*Biography, error) {
	for key, art := range media.Icons {
		art.Lives = nil
		for _, id := range art.Subjects {
			person := dir.People[id]
			if person == nil {
				return nil, fmt.Errorf("unknown subject %s on icon %s", id, key)
			}
			person.Media = append(person.Media, key)
		}
	}
	for _, p := range dir.People {
		slices.Sort(p.Media)
	}
	// Join by source heading so a reordered edition cannot silently change a URI.
	positions := map[string]string{}
	for key, l := range dir.Lives {
		if !entityID.MatchString(key) || l.Heading == "" || len(l.Subjects) == 0 {
			return nil, fmt.Errorf("invalid life %s", key)
		}
		l.URI = "#life/" + key
		if l.Fixed != "" {
			pos := l.Fixed + "|" + l.Heading
			if positions[pos] != "" || l.Text != "" {
				return nil, fmt.Errorf("duplicate source life %s", pos)
			}
			if !fixedKey.MatchString(l.Fixed) {
				return nil, fmt.Errorf("invalid Julian key for %s", key)
			}
			l.Source = prologueMarkdown + l.Fixed[:2] + "/" + l.Fixed + ".md"
			positions[pos] = key
		} else if l.Orthocal == nil && (l.Text == "" || len(l.References) == 0) {
			return nil, fmt.Errorf("missing editorial text or reference for %s", key)
		}
		for _, ref := range l.References {
			u, err := url.Parse(ref)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" {
				return nil, fmt.Errorf("invalid reference for %s", key)
			}
		}
		for _, id := range l.Subjects {
			person := dir.People[id]
			if person == nil {
				return nil, fmt.Errorf("unknown subject %s in %s", id, key)
			}
			person.Lives = append(person.Lives, key)
			// Portraits follow their subjects. A planner scene belongs only
			// to the accounts that explicitly reference that feast.
			for _, image := range person.Media {
				if media.Icons[image].Feast == "" && !slices.Contains(l.Media, image) {
					l.Media = append(l.Media, image)
				}
			}
		}
		for _, id := range l.Media {
			icon := media.Icons[id]
			if icon == nil {
				return nil, fmt.Errorf("unknown media %s in %s", id, key)
			}
			icon.Lives = append(icon.Lives, key)
		}
	}
	fixedLives := map[string][]*Biography{}
	for fixed, day := range book {
		for _, source := range day.Lives {
			pos := fixed + "|" + source.Heading
			l := dir.Lives[positions[pos]]
			if l == nil {
				return nil, fmt.Errorf("missing or duplicate biography mapping for %s", pos)
			}
			delete(positions, pos)
			l.Text = source.Text
			fixedLives[fixed] = append(fixedLives[fixed], l)
		}
	}
	if len(positions) > 0 {
		return nil, fmt.Errorf("%d biography mappings missing from source", len(positions))
	}
	for _, p := range dir.People {
		slices.Sort(p.Lives)
	}
	for _, art := range media.Icons {
		slices.Sort(art.Lives)
	}
	return fixedLives, nil
}
