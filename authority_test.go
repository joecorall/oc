package main

import (
	"bytes"
	"encoding/csv"
	"slices"
	"strings"
	"testing"
)

func TestAuthorityCatalogue(t *testing.T) {
	var c SaintCatalogue
	load("data/saints.json", &c)
	labels, err := c.index()
	if err != nil {
		t.Fatal(err)
	}
	for label, q := range map[string]string{
		"11-17|St. Sebastian (Dabovich) of Jackson (1940) (Serbia).":                 "Q18400083",
		"11-29|St. Mardarije of Libertyville (1935) (Serbia).":                       "Q18245715",
		"10-30|New Hiero-confessor Varnava (Nastic) of Bosnia (1964).":               "Q7916020",
		"12-04|St. Gennadius, archbishop of Novgorod (1504).":                        "Q2639285",
		"12-04|Venerable John Damascene (760).":                                      "Q51884",
		"12-04|Света великомученица Варвара":                                         "Q192816",
		"06-01|Venerable Justin (Popovich) of Chelije in Serbia (1979) (Serbia).":    "Q1283722",
		"04-29|St. Basil, bishop of Ostrog in Montenegro (Serbia) (1671).":           "Q1277678",
		"07-04|Свети свештеномученик Сава Горњокарловачки":                           "Q136913",
		"07-26|St. Sava III, archbishop of Serbia (1316) (Greek).":                   "Q1565496",
		"06-20|Преподобни Наум Охридски":                                             "Q350061",
		"12-23|St. Nahum of Ochrid, enlightener of the Bulgarians (910) (Bulgaria).": "Q350061",
	} {
		ids := labels[keyLabel(label)]
		if len(ids) != 1 || c.People[ids[0]].Wikidata != q {
			t.Errorf("incorrect authority for %s: %v", label, ids)
		}
	}
	if c.Redirects["s-cc306c10e25e"] != "s-07ba17d61f5c" {
		t.Fatal("lost Angelina's other bookmark")
	}
	if ids := labels[keyLabel("01-18|Venerable Cyril, schemamonk, and Venerable Maria, schemanun (1337) (parents of St. Sergius of Radonezh).")]; !slices.Equal(ids, []string{"cyril-radonezh", "maria-radonezh"}) {
		t.Fatal("wrong Cyril", ids)
	}
}

func TestSharedCommemorationAuthorities(t *testing.T) {
	var c SaintCatalogue
	load("data/saints.json", &c)
	want := []string{"s-c531d1ab38bd", "entry-1a56afd2f4cc448f"}
	for _, label := range []string{
		"07-19|Свети Стефан, Деспот српски и преподобна Евгенија (Лазаревић)",
		"07-19|Blessed Stephen Lazarevich, king of Serbia (1427), and his mother St. Militsa (Eugenia in schema) (1405).",
	} {
		if got := c.Links[label]; !slices.Equal(got, want) {
			t.Errorf("wrong subjects for %s: %v", label, got)
		}
	}
	for i, path := range []string{"July/19-06.htm", "July/19-07.htm"} {
		got, err := c.citationSubjects(path, want)
		if err != nil || !slices.Equal(got, want[i:i+1]) {
			t.Errorf("wrong subject for %s: %v (%v)", path, got, err)
		}
	}
	if c.People[want[0]].Wikidata != "Q336531" || c.People[want[1]].Wikidata != "Q439595" {
		t.Error("wrong external authority for Stefan or Milica")
	}

	pair := c.Links["11-18|Martyrs Zacchaeus the Deacon and Alphaeus, of Caesarea in Palestine (303)."]
	if got, err := c.citationSubjects("November/18-03.htm", pair); err != nil || len(pair) != 2 || !slices.Equal(got, pair) {
		t.Errorf("lost a subject of the shared Caesarea account: %v (%v)", got, err)
	}

	martyrs := c.Links["07-09|Martyrs Patermuthius, Coprius, and Alexander the Soldier, in Egypt (361)."]
	ascetics := c.Links["07-09|Sts. Patermuthius and Coprius, ascetics of Egypt (4th c.)."]
	if len(martyrs) != 3 || len(ascetics) != 2 || slices.ContainsFunc(ascetics, func(id string) bool {
		return slices.Contains(martyrs, id)
	}) {
		t.Error("conflated the two Egyptian pairs", martyrs, ascetics)
	}
}

func TestMultipleAccountsKeepTheirOriginalURIs(t *testing.T) {
	var c SaintCatalogue
	var lives map[string]Biography
	load("data/saints.json", &c)
	load("data/biographies.json", &lives)
	for _, tc := range []struct{ retired, person, first, second string }{
		{"s-c2282ea03da0", "s-3c75b27bec56", "ohrid-s-c2282ea03da0", "ohrid-s-3c75b27bec56"},   // Naum
		{"s-34816b1131a3", "s-b6e0f841f550", "ohrid-s-b6e0f841f550", "ohrid-aee23819d5c640f1"}, // Andronicus
		{"s-6fc15413a67a", "s-6cc55f7d2841", "ohrid-f5d7222706ab2425", "ohrid-s-6cc55f7d2841"}, // Timon
	} {
		if c.Redirects[tc.retired] != tc.person {
			t.Errorf("lost bookmark for %s", tc.retired)
		}
		for _, key := range []string{tc.first, tc.second} {
			if !slices.Contains(lives[key].Subjects, tc.person) {
				t.Errorf("missing %s in %s", tc.person, key)
			}
		}
	}
}

func TestSynaxisSubjects(t *testing.T) {
	var c SaintCatalogue
	load("data/saints.json", &c)
	var hierarchs, nearCaves []string
	for label, subjects := range c.Links {
		switch {
		case strings.HasPrefix(label, "08-30|Synaxis of the Serbian Hierarchs:"):
			hierarchs = subjects
		case strings.HasPrefix(label, "09-28|Synaxis of the Saints of the Kievan Caves Monastery, venerated in the near caves"):
			nearCaves = subjects
		}
	}
	if len(hierarchs) != 15 || !slices.Contains(hierarchs, "sava-serbia") || !slices.Contains(hierarchs, "s-cb555d404783") {
		t.Fatal("missing Serbian hierarchs", hierarchs)
	}
	// Sava III is named in the Prologue but absent from this diocesan list.
	if slices.Contains(hierarchs, "entry-e96c93a4dd1010f3") || !slices.Contains(c.Links["SYNAXIS OF THE HOLY SERBIAN ENLIGHTENERS AND TEACHERS"], "entry-e96c93a4dd1010f3") {
		t.Error("the witnesses disagree about Sava III")
	}
	for path, want := range map[string]string{
		"August/30-08.htm": "Q12757071",
		"August/30-09.htm": "Q1291420",
		"August/30-10.htm": "Q9265105",
	} {
		got, err := c.citationSubjects(path, hierarchs)
		if err != nil || len(got) != 1 || c.People[got[0]].Wikidata != want {
			t.Errorf("wrong patriarch for %s: %v (%v)", path, got, err)
		}
	}
	if len(nearCaves) != 62 || !slices.Contains(nearCaves, "caves-presbyter") || slices.Contains(nearCaves, "caves-soldier") ||
		!slices.Contains(nearCaves, "athanasius-near") || slices.Contains(nearCaves, "athanasius-far") {
		t.Error("incorrect membership of the Near Caves synaxis", nearCaves)
	}
}

func TestAuthorityConflicts(t *testing.T) {
	for name, change := range map[string]func(*SaintCatalogue){
		"same entity":        func(c *SaintCatalogue) { c.People["b"].Wikidata = "Q1" },
		"same LC name":       func(c *SaintCatalogue) { c.People["b"].LCCN = "n12345678" },
		"wrong LC namespace": func(c *SaintCatalogue) { c.People["a"].LCCN = "sh12345678" },
		"unreviewed":         func(c *SaintCatalogue) { c.People["a"].Entry = true },
		"missing revision":   func(c *SaintCatalogue) { c.People["a"].Revision = 0 },
		"redirect loop":      func(c *SaintCatalogue) { c.Redirects = map[string]string{"old": "old"} },
		"invalid Julian day": func(c *SaintCatalogue) { c.Links = map[string][]string{"02-30|George": {"a"}} },
		"ambiguous heading":  func(c *SaintCatalogue) { c.Links = map[string][]string{"George.": {"a"}, "GEORGE": {"b"}} },
		"repeated ID":        func(c *SaintCatalogue) { c.Links = map[string][]string{"George": {"a", "a"}} },
		"unknown subject":    func(c *SaintCatalogue) { c.LifeSubjects = map[string][]string{"May/01.htm": {"x"}} },
	} {
		t.Run(name, func(t *testing.T) {
			c := SaintCatalogue{People: map[string]*Saint{
				"a": {Name: "George of A", Authority: Authority{Wikidata: "Q1", LCCN: "n12345678", Revision: 1, Forms: map[string]string{"en": "George"}}},
				"b": {Name: "George of B", Authority: Authority{Wikidata: "Q2", Revision: 2, Forms: map[string]string{"en": "George"}}},
			}}
			labels, err := c.index()
			if err != nil || labels["george"] != nil {
				t.Fatal("search forms must not auto-match", err)
			}
			change(&c)
			if _, err := c.index(); err == nil {
				t.Fatal("accepted invalid authority")
			}
		})
	}
}

func TestCitationAndReport(t *testing.T) {
	const path = "December/04-01.htm"
	const date = "2026-12-17"
	c := SaintCatalogue{LifeSubjects: map[string][]string{path: {"barbara"}}}
	ids := []string{"barbara", "juliana"}
	if got, err := c.citationSubjects(path, ids); err != nil || !slices.Equal(got, ids[:1]) {
		t.Fatal(got, err)
	}
	if got, err := c.citationSubjects("May/01.htm", ids); err != nil || len(got) != 0 {
		t.Fatal("unverified attribution", got, err)
	}
	if _, err := c.citationSubjects(path, ids[1:]); err == nil {
		t.Fatal("assigned to the wrong saint")
	}
	if _, err := c.citationSubjects("../bad.htm", ids); err == nil {
		t.Fatal("invalid citation")
	}
	dir := SaintDirectory{
		People: map[string]*Saint{
			"barbara": {Name: "St. Barbara", References: []string{holyTrinityLives + path}, Authority: Authority{Wikidata: "Q192816", Revision: 12, LCCN: "n83059080"}},
			"juliana": {Name: "St. Juliana"},
			"unknown": {Name: "Barbara elsewhere", Entry: true},
		},
		Dates:        map[string]map[string][]string{date: {"Eastern": ids}},
		attestations: []attestation{{date, "12-04", "Eastern", "Barbara, Juliana", ids, []string{path}}, {date, "12-04", "Orthocal", "Barbara elsewhere", []string{"unknown"}, nil}},
	}
	var buf bytes.Buffer
	if err := dir.writeAuthorities(&buf); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil || len(rows) != 4 {
		t.Fatal(err)
	}
	field := func(row int, key string) string { return rows[row][slices.Index(rows[0], key)] }
	if field(1, "name_authority") != "https://id.loc.gov/authorities/names/n83059080" || !strings.HasSuffix(field(1, "evidence"), "/12") || field(1, "assigned_citations") != holyTrinityLives+path || field(2, "assigned_citations") != "" || field(2, "source_line_citations") != holyTrinityLives+path {
		t.Fatal(rows)
	}
	if field(3, "candidate_ids") != "barbara" || field(3, "status") != "review" || field(3, "wikidata") != "" {
		t.Fatal("suggestion changed identity", rows[3])
	}
}

func TestYearDiscrepancies(t *testing.T) {
	dir := SaintDirectory{attestations: []attestation{
		{label: "St. Gennadius (1504).", ids: []string{"g"}},
		{label: "St. Gennadius (1505)", ids: []string{"g"}},
		{label: "St. Gennadius (1505)", ids: []string{"g"}},
		{label: "St. Juvenaly (1796)", ids: []string{"a"}},
		{label: "St. Juvenal (458)", ids: []string{"b"}},
		{label: "Two saints (1503)", ids: []string{"a", "g"}},
	}}
	if years := dir.differingYears(); len(years) != 1 || !slices.Equal(years["g"], []string{"1504", "1505"}) {
		t.Fatal(years)
	}
}

func TestSeparateLCRecord(t *testing.T) {
	c := SaintCatalogue{People: map[string]*Saint{"local": {Name: "Local", Authority: Authority{LCCN: "n12345678", LCHeading: "Local, Saint"}}}}
	if _, err := c.index(); err != nil {
		t.Fatal(err)
	}
	c.People["local"].LCHeading = ""
	if _, err := c.index(); err == nil {
		t.Fatal("unverified standalone LC number")
	}
}

func TestReviewDecisionsAreScoped(t *testing.T) {
	dir := SaintDirectory{
		People:       map[string]*Saint{"one": {Name: "John", Entry: true}, "two": {Name: "John"}, "three": {Name: "John"}},
		Dates:        map[string]map[string][]string{"2027-01-01": {"Eastern": {"one", "two", "three"}}, "2027-01-02": {"Eastern": {"one", "two"}}},
		attestations: []attestation{{"2027-01-01", "12-19", "Eastern", "John", []string{"one"}, nil}, {"2027-01-02", "12-20", "Eastern", "John", []string{"one"}, nil}},
		reviews:      map[string]AuthorityReview{"one": {Date: "2026-12-18", Fixed: "12-19", Held: []string{"two"}, Note: "Insufficient evidence."}},
	}
	if err := dir.validateReviews(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := dir.writeAuthorities(&buf); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	field := func(n int, col string) string { return rows[n][slices.Index(rows[0], col)] }
	if field(1, "candidate_ids") != "three" || field(1, "uncertain_ids") != "two" || field(2, "candidate_ids") != "two" || field(2, "review_note") != "" {
		t.Fatal(rows)
	}
	r := dir.reviews["one"]
	r.Distinct = []string{"two"}
	dir.reviews["one"] = r
	if dir.validateReviews() == nil {
		t.Fatal("accepted contradictory decisions")
	}
}

func TestSavedComparisons(t *testing.T) {
	var c SaintCatalogue
	load("data/saints.json", &c)
	dir := SaintDirectory{People: c.People}
	load("data/authority-reviews.json", &dir.reviews)
	if err := dir.validateReviews(); err != nil {
		t.Fatal(err)
	}
	if c.Redirects["s-c0723945cec0"] != "s-ad7f6a363fae" || c.People["s-ad7f6a363fae"].Wikidata != "Q26925" {
		t.Fatal("lost James, brother of the Lord")
	}
	if c.People["s-e03c28c50d59"].LCCN != "" || dir.reviews["s-e03c28c50d59"].LC != "ambiguous" {
		t.Fatal("unverified Zosimas attribution")
	}
}
