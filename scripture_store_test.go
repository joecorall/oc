package main

import (
	"bytes"
	"reflect"
	"testing"
)

func TestBookRows(t *testing.T) {
	chapters := map[int]map[int]string{
		10: {1: "† note"},
		2:  {10: "", 2: "Ἐν ἀρχῇ", 1: "Ријеч"},
	}
	raw, err := encodeBook(chapters)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"chapter":2,"verse":1,"text":"Ријеч"}
{"chapter":2,"verse":2,"text":"Ἐν ἀρχῇ"}
{"chapter":2,"verse":10,"text":""}
{"chapter":10,"verse":1,"text":"† note"}
`
	if string(raw) != want {
		t.Fatalf("unexpected verse order or formatting: %s", raw)
	}
	got, err := decodeBook(raw)
	if err != nil || !reflect.DeepEqual(got, chapters) {
		t.Fatalf("round trip: %v, %v", got, err)
	}
}

func TestInvalidBookRows(t *testing.T) {
	first := []byte("{\"chapter\":1,\"verse\":2,\"text\":\"a\"}\n")
	for _, raw := range [][]byte{nil, bytes.Repeat(first, 2),
		append(first, []byte(`{"chapter":1,"verse":1,"text":"b"}`)...),
		[]byte(`{"chapter":2,"verse":1}`), []byte(`{"chapter":1,"verse":0,"text":"x"}`), []byte("bad json")} {
		if _, err := decodeBook(raw); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
