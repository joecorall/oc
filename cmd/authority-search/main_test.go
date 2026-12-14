package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLCIndex(t *testing.T) {
	in := `{"@graph":[{"@id":"http://id.loc.gov/authorities/names/n12345678","skos:prefLabel":["John, of Damascus, Saint",{"@value":"Јован"}]}]}
{"@graph":[{"@id":"http://id.loc.gov/authorities/names/n12345679","skos:prefLabel":{"@value":"An\u006ea"}}]}`
	var buf bytes.Buffer
	if err := indexLC(strings.NewReader(in), &buf); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "lccn,heading\nn12345678,\"John, of Damascus, Saint\"\nn12345679,Anna\n" {
		t.Fatal(buf.String())
	}
	if err := indexLC(strings.NewReader("broken"), &buf); err == nil {
		t.Fatal("accepted empty index")
	}
}

func TestSearchDoesNotApproveCandidates(t *testing.T) {
	in := `local_uri,preferred_name,kind,wikidata,name_authority,heading,wikidata_review,lc_review,lc_heading
#saint/one,St. John of Damascus,person,,,John of Damascus,,,
#saint/one,St. John of Damascus,person,,,Saint John of Damascus,,,
#saint/two,Other,person,,https://id.loc.gov/authorities/names/n23456789,Other,,,Other
`
	q, err := readQueue(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(q.rows) != 2 {
		t.Fatal("duplicate local record")
	}
	err = q.wikidata(strings.NewReader(`{"results":{"bindings":[{"id":{"value":"http://www.wikidata.org/entity/Q1"},"en":{"value":"John of Damascus"},"rev":{"value":"100"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	err = q.lcNames(strings.NewReader("lccn,heading\nn12345678,\"John, of Damascus, Saint\"\nn23456789,Other\n"))
	if err != nil {
		t.Fatal(err)
	}
	r := q.rows[0]
	if len(r.wikidata) != 1 || len(r.library) != 1 || r.lc != "" || r.wd != "" || len(q.rows[1].library) != 1 {
		t.Fatalf("unexpected candidates: %+v", r)
	}
	if result("", "ambiguous", r.library) != "ambiguous" || result("", "", nil) != "no candidate in snapshot" {
		t.Fatal("lost review state")
	}
}
