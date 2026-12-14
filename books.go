package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// A section belongs to an edition of a book. A rule selects sections by
// liturgical occasion and can reuse the same office at different times.
type Office struct {
	URI, Title string
	File       string      `json:",omitempty"`
	Part       string      `json:",omitempty"`
	Season     string      `json:",omitempty"`
	Text       []Paragraph `json:",omitempty"`
}

type LiturgicalBook struct {
	Title, Kind, Language, Source, Rights, Coverage string
	Sections                                        map[string]*Office
}

type OfficeLibrary struct {
	Books map[string]LiturgicalBook
	Rules map[string]map[string]string
}

func (lib OfficeLibrary) section(ref string) *Office {
	book, part, _ := strings.Cut(ref, "/")
	return lib.Books[book].Sections[part]
}

func (lib OfficeLibrary) validate(profiles map[string]Profile) error {
	for id, p := range profiles {
		rule := lib.Rules[p.PrayerRule]
		for _, occasion := range []string{"morning-prayers", "before-sleep", "bright", "pascha-morning-prayers", "pascha-before-sleep", "ascension-morning-prayers", "ascension-before-sleep"} {
			if lib.section(rule[occasion]) == nil {
				return fmt.Errorf("profile %s has no office for %s in rule %q", id, occasion, p.PrayerRule)
			}
		}
	}
	return nil
}

func officeLibrary(profiles map[string]Profile) (OfficeLibrary, error) {
	var lib OfficeLibrary
	load("data/books.json", &lib)
	if err := lib.validate(profiles); err != nil {
		return lib, err
	}
	bundles := map[string]PrayerBook{}
	for id, b := range lib.Books {
		if !entityID.MatchString(id) || b.Title == "" || b.Kind == "" || b.Language == "" || b.Source == "" || b.Rights == "" || b.Coverage == "" || len(b.Sections) == 0 {
			return lib, fmt.Errorf("invalid edition %s", id)
		}
		for name, o := range b.Sections {
			if !entityID.MatchString(name) || o.Title == "" || filepath.Base(o.File) != o.File || filepath.Ext(o.File) != ".json" {
				return lib, fmt.Errorf("invalid section %s/%s", id, name)
			}
			o.URI = "#book/" + id + "/" + name
			if o.Part == "" {
				load("data/"+o.File, &o.Text)
			} else {
				if bundles[o.File] == nil {
					var bundle PrayerBook
					load("data/"+o.File, &bundle)
					bundles[o.File] = bundle
				}
				o.Text = bundles[o.File][o.Part]
			}
			if len(o.Text) == 0 {
				return lib, fmt.Errorf("empty office %s", o.URI)
			}
			if o.Season != "" {
				text, err := seasonalOffice(o.Text, o.Season)
				if err != nil {
					return lib, fmt.Errorf("%s: %w", o.URI, err)
				}
				o.Text = text
			}
		}
	}
	return lib, nil
}
