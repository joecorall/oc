package main

import (
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strings"
	"time"

	"github.com/joecorall/oc/internal/snapshot"
)

const orthocalRevision = "312e9277494533ef8f41059e79fbf8e1e41eb4cf"
const orthocalStories = "data/saints/orthocal.json"

type orthocalOccasion struct {
	Date      string
	Civil     bool `json:",omitempty"`
	Tradition string
}

type orthocalStory struct {
	ID int
	orthocalOccasion
	Heading, Text string
}

// The monthly API omits narratives. Join the two upstream fixtures by Day
// primary key, including stories that have no corresponding monthly name.
func importStories() error {
	const base = "https://raw.githubusercontent.com/brianglass/orthocal-python/" + orthocalRevision + "/fixtures/"
	var rows []struct {
		Model  string
		PK     int
		Fields struct{ Month, Day int }
	}
	raw, err := fetch(base+"calendarium.json", "calendarium.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return err
	}
	dates := map[int]string{}
	for _, row := range rows {
		if row.Model == "calendarium.day" {
			dates[row.PK] = fmt.Sprintf("%02d-%02d", row.Fields.Month, row.Fields.Day)
		}
	}
	var records []struct {
		Model  string
		PK     int
		Fields struct {
			Day                     int
			Title, Story, Tradition string
			Civil                   bool `json:"new_style"`
		}
	}
	raw, err = fetch(base+"commemorations.json", "commemorations.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &records); err != nil {
		return err
	}
	var stories []orthocalStory
	for _, row := range records {
		f := row.Fields
		if row.Model != "commemorations.daycommemoration" || strings.TrimSpace(f.Story) == "" {
			continue
		}
		// Preserve paragraph and list boundaries without passing HTML to the reader.
		body := strings.NewReplacer("</p>", "\n\n", "<li>", "• ", "</li>", "\n\n").Replace(f.Story)
		body = strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(body, "")))
		occasion := orthocalOccasion{dates[f.Day], f.Civil, f.Tradition}
		if _, err := time.Parse("01-02", occasion.Date); err != nil || body == "" || f.Title == "" ||
			!slices.Contains([]string{"common", "slavic", "greek"}, f.Tradition) {
			return fmt.Errorf("invalid Orthocal story %d on day %d", row.PK, f.Day)
		}
		stories = append(stories, orthocalStory{row.PK, occasion, f.Title, body})
	}
	if len(stories) == 0 {
		return fmt.Errorf("empty Orthocal story fixture")
	}
	return snapshot.JSON(orthocalStories, stories)
}

// Modern commemorations follow the civil calendar. The catalogue's reviewed
// name links are scoped by Julian date, even for these civil observances.
func (dir *SaintDirectory) addStories(days []Day, resolve func(string, string, bool) []string) (map[string][]*Biography, error) {
	var rows []orthocalStory
	load(orthocalStories, &rows)
	civil := map[string]string{}
	for _, d := range days {
		civil[d.Date[5:]] = d.Fixed
	}
	byDate := map[string][]*Biography{}
	for _, row := range rows {
		date, scope := row.Date, row.Date
		if row.Civil {
			scope = civil[row.Date]
			date = "civil-" + row.Date
		}
		key := fmt.Sprintf("orthocal-%d", row.ID)
		if dir.Lives[key] != nil || row.ID <= 0 || row.Text == "" {
			return nil, fmt.Errorf("invalid or duplicate story %s", key)
		}
		life := &Biography{
			Heading: row.Heading, Text: row.Text, Orthocal: &row.orthocalOccasion,
			Subjects: resolve(scope, row.Heading, false),
			Source:   "https://github.com/brianglass/orthocal-python/blob/" + orthocalRevision + "/fixtures/commemorations.json",
		}
		dir.Lives[key] = life
		byDate[date] = append(byDate[date], life)
	}
	return byDate, nil
}
