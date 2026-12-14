package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/joecorall/oc/internal/snapshot"
)

type Life struct{ Heading, Text string }
type PrologueDay struct {
	Date                                    string `json:"date_julian"`
	Lives                                   []Life
	Hymn, Reflection, Contemplation, Homily string
}
type Prologue struct{ Days []PrologueDay }

func (p Prologue) index() (map[string]PrologueDay, error) {
	out := map[string]PrologueDay{}
	for _, d := range p.Days {
		if len(d.Lives) == 0 || len(out[d.Date].Lives) > 0 {
			return nil, fmt.Errorf("invalid Prologue date %s", d.Date)
		}
		for i, l := range d.Lives {
			if d.Date == "05-29" && l.Text == "" && strings.Contains(l.Heading, "USTIUG") {
				d.Lives[i].Text = "John grew up in Pukhovo, near Ustiug, and practiced fasting from childhood. He died in 1494 and was buried by the Dormition Cathedral in Ustiug.\n\nEditorial note based on the Orthodox Church in America’s life for May 29. The Prologue lists only his name."
				continue
			}
			if l.Heading == "" || l.Text == "" {
				return nil, fmt.Errorf("empty life on %s", d.Date)
			}
		}
		out[d.Date] = d
	}
	if len(out) != 366 {
		return nil, fmt.Errorf("incomplete Prologue")
	}
	return out, nil
}

type Paragraph struct{ Kind, Text string }
type PrayerBook map[string][]Paragraph

// Only import the body of the two prayer rules. No publisher markup or scripts.
var paragraphs = regexp.MustCompile(`(?s)<(p|h2|h3)([^>]*)>(.*?)</(?:p|h2|h3)>`)

func prayers() error {
	out := PrayerBook{}
	for _, name := range []string{"morning-prayers", "before-sleep"} {
		page, e := fetch("https://app.ochrid.com/prayers/"+name, name)
		if e != nil {
			return e
		}
		_, s, ok := strings.Cut(string(page), `<div class="reading is-prayer">`)
		if !ok {
			return fmt.Errorf("prayer book content not found: %s", name)
		}
		s, _, _ = strings.Cut(s, "</div>")
		for _, m := range paragraphs.FindAllStringSubmatch(s, -1) {
			kind := "prayer"
			if m[1] != "p" {
				kind = "heading"
			} else if strings.Contains(m[2], "rubric") {
				kind = "rubric"
			}
			text := strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(m[3], ""))), " ")
			if text != "" {
				out[name] = append(out[name], Paragraph{kind, text})
			}
		}
		if len(out[name]) < 45 {
			return fmt.Errorf("incomplete %s", name)
		}
	}
	return snapshot.JSON("data/prayers.json", out)
}

const paschalTroparion = "Christ has risen from the dead. By His death He trampled death underfoot and granted life to those in the tombs. (Three times)"
const paschalHymn = "The angel called to the one full of grace, “Rejoice, pure Virgin! Once more I say, rejoice! Your Son has risen from the tomb on the third day and raised the dead. Rejoice, all peoples!” Be radiant, be radiant, new Jerusalem, for the Lord’s glory has dawned upon you. Exult now and be glad, O Zion. And you, pure Theotokos, delight in the rising of your Son."

// The evening of the leave-taking follows the change after Liturgy.
// This is a home prayer aid, not a liturgical service schedule.
func prayerKey(d Day, evening bool) string {
	suffix := "morning-prayers"
	if evening {
		suffix = "before-sleep"
	}
	if d.Cycle != "Pentecostarion" {
		return suffix
	}
	if d.Offset <= 6 {
		return "bright"
	}
	if d.Offset < 39 || d.Offset == 39 && !evening {
		return "pascha-" + suffix
	}
	if d.Offset < 49 || d.Offset == 49 && !evening {
		return "ascension-" + suffix
	}
	return suffix
}

func seasonalOffice(base []Paragraph, season string) ([]Paragraph, error) {
	if season != "pascha" && season != "ascension" {
		return nil, fmt.Errorf("unknown seasonal rule %s", season)
	}
	var text []Paragraph
	opening, hymn := 0, 0
	for _, p := range base {
		if strings.HasPrefix(p.Text, "O Heavenly King") {
			opening++
			if season == "ascension" {
				continue
			}
			p.Text = paschalTroparion
		}
		if strings.HasPrefix(p.Text, "It is truly meet") {
			hymn++
			if season == "pascha" {
				p.Text = paschalHymn
			}
		}
		text = append(text, p)
	}
	if opening != 1 || hymn != 1 {
		return nil, fmt.Errorf("check seasonal rubric")
	}
	return text, nil
}
