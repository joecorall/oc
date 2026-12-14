package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type bible map[string]map[int]map[int]string

var editionIDs = []string{"eng-web", "eng-lxx2012", "srp1868", "grcbyz"}
var ntBooks = strings.Fields("MAT MRK LUK JHN ACT ROM 1CO 2CO GAL EPH PHP COL 1TH 2TH 1TI 2TI TIT PHM HEB JAS 1PE 2PE 1JN 2JN 3JN JUD REV")

// Each translation has one rights and provenance record shared by every
// verse in its snapshot. The checksum identifies the input XML, not the ZIP.
type Edition struct {
	Title, Language, Rights, Publisher, Source, Notice, SHA256 string
}

type Verse struct {
	VerseRef
	Translation string
	Edition     Edition
	Text        string
	TextualNote bool
}

func (s *Scripture) Lookup(id string, ref VerseRef) (Verse, bool) {
	text := s.Editions[id].verse(ref)
	edition, ok := s.Metadata[id]
	if !ok || text == "" {
		return Verse{}, false
	}
	clean, note := strings.CutPrefix(text, "† ")
	return Verse{ref, id, edition, clean, note}, true
}

func editionInfo() map[string]Edition {
	var meta map[string]Edition
	load("data/bible/editions.json", &meta)
	return meta
}

func readBible(missingOnly bool) error {
	meta := editionInfo()
	for _, id := range editionIDs {
		if missingOnly {
			if _, err := readEdition(id); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		if err := importEdition(id, meta[id]); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
	}
	return nil
}

func importEdition(id string, edition Edition) error {
	raw, err := fetch(edition.Source, id+".zip")
	if err != nil {
		return err
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return err
	}
	f, err := z.Open(id + "_usfx.xml")
	if err != nil {
		return err
	}
	defer f.Close()
	xmlData, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	b, err := parseBible(xmlData)
	if err != nil {
		return err
	}
	if id == "eng-lxx2012" {
		if len(b["GEN"]) != 50 || len(b["WIS"]) == 0 {
			return fmt.Errorf("incomplete Septuagint")
		}
	} else {
		for code := range b {
			if !slices.Contains(ntBooks, code) {
				delete(b, code)
			}
		}
		if len(b) != len(ntBooks) || b["LUK"][18][18] == "" {
			return fmt.Errorf("incomplete New Testament")
		}
	}
	if hash := fmt.Sprintf("%x", sha256.Sum256(xmlData)); hash != edition.SHA256 {
		return fmt.Errorf("USFX source changed to %s, review the new edition before updating data/bible/editions.json", hash)
	}
	return writeEdition(id, b)
}

func parseBible(raw []byte) (bible, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	result := bible{}
	var key string
	var verse strings.Builder
	for {
		tok, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		switch x := tok.(type) {
		case xml.StartElement:
			switch x.Name.Local {
			case "v":
				for _, a := range x.Attr {
					if a.Name.Local == "bcv" {
						key = a.Value
					}
				}
				verse.Reset()
			case "f":
				// These three WEB readings have a textual variant only in a note.
				if verse.Len() == 0 && (key == "LUK.17.36" || key == "ACT.8.37" || key == "ACT.15.34") {
					var note struct {
						Text  string `xml:"ft"`
						Quote string `xml:"fqa"`
					}
					if e = dec.DecodeElement(&note, &x); e != nil {
						return nil, e
					}
					if note.Text != "" {
						verse.WriteString("† " + note.Text + " " + note.Quote)
					}
					continue
				}
				if e = dec.Skip(); e != nil {
					return nil, e
				}
			case "x", "fig", "s", "r":
				if e = dec.Skip(); e != nil {
					return nil, e
				}
			case "ve":
				parts := strings.Split(key, ".")
				if len(parts) != 3 {
					continue
				}
				book := parts[0]
				c, _ := strconv.Atoi(parts[1])
				v, _ := strconv.Atoi(parts[2])
				if result[book] == nil {
					result[book] = map[int]map[int]string{}
				}
				if result[book][c] == nil {
					result[book][c] = map[int]string{}
				}
				result[book][c][v] = strings.Join(strings.Fields(verse.String()), " ")
				key = ""
			}
		case xml.CharData:
			if key != "" {
				verse.Write(x)
			}
		}
	}
	return result, nil
}

var codes = map[string]string{
	"1 Chronicles": "1CH", "2 Chronicles": "2CH", "Tobit": "TOB", "Letter of Jeremiah": "LJE", "Susanna": "SUS", "1 Maccabees": "1MA", "2 Maccabees": "2MA", "3 Maccabees": "3MA", "4 Maccabees": "4MA", "1 Samuel": "1SA", "2 Samuel": "2SA", "Ezra": "EZR", "Hosea": "HOS", "Judith": "JDT", "Nahum": "NAM", "Esther": "EST", "Song of Songs": "SNG", "Haggai": "HAG", "Ecclesiastes": "ECC", "Obadiah": "OBA", "Psalms": "PSA", "1 Esdras": "1ES", "Lamentations": "LAM", "Ruth": "RUT", "Sirach": "SIR", "Prayer of Manasseh": "MAN", "Habakkuk": "HAB", "Bel and the Dragon": "BEL",
	"Malachi": "MAL", "Leviticus": "LEV", "Song of the Three": "S3Y", "Baruch": "BAR",
	"Matthew": "MAT", "Matt": "MAT", "Mark": "MRK", "Luke": "LUK", "John": "JHN", "Acts": "ACT", "Romans": "ROM", "1 Corinthians": "1CO", "2 Corinthians": "2CO", "Galatians": "GAL", "Ephesians": "EPH", "Philippians": "PHP", "Colossians": "COL", "1 Thessalonians": "1TH", "2 Thessalonians": "2TH", "1 Timothy": "1TI", "2 Timothy": "2TI", "Titus": "TIT", "Philemon": "PHM", "Revelation": "REV", "Hebrews": "HEB", "James": "JAS", "1 Peter": "1PE", "2 Peter": "2PE", "1 John": "1JN", "2 John": "2JN", "3 John": "3JN", "Jude": "JUD",
	"Isaiah": "ISA", "Genesis": "GEN", "Proverbs": "PRO", "Daniel": "DAN", "Wisdom of Solomon": "WIS", "Jeremiah": "JER", "Exodus": "EXO", "Ezekiel": "EZK", "Jonah": "JON", "Job": "JOB", "Judges": "JDG", "3[1] Kings": "1KI", "4[2] Kings": "2KI", "Micah": "MIC", "Numbers": "NUM", "Joshua": "JOS", "Amos": "AMO", "Joel": "JOL", "Zechariah": "ZEC", "Zephaniah": "ZEP", "Deuteronomy": "DEU",
}
var reference = regexp.MustCompile(`^(.+?) ([0-9:, -]+)$`)

func hasBook(part string) bool {
	m := reference.FindStringSubmatch(part)
	return m != nil && codes[m[1]] != ""
}

func position(s string, c int) (int, int) {
	if prefix, suffix, ok := strings.Cut(s, ":"); ok {
		c, _ = strconv.Atoi(prefix)
		s = suffix
	}
	v, _ := strconv.Atoi(s)
	return c, v
}

// VerseRef is edition-relative. Never use verse positions in another
// translation without applying that edition's versification first.
type VerseRef struct {
	Book            string
	Chapter, Number int
}

// A zero chapter marks a section heading in a composite reading.
func (v VerseRef) MarshalText() ([]byte, error) {
	if v.Chapter == 0 {
		return []byte("# " + v.Book), nil
	}
	return []byte(fmt.Sprintf("%s.%d.%d", v.Book, v.Chapter, v.Number)), nil
}

func (b bible) verse(v VerseRef) string { return b[v.Book][v.Chapter][v.Number] }

// Reject the entire reading if any requested verse is absent in this edition.
func (b bible) passage(ref string) []VerseRef {
	var out []VerseRef
	lastBook := ""
	for _, part := range strings.Split(ref, ";") {
		part = strings.TrimSpace(part)
		if len(part) > 1 && part[0] >= '0' && part[0] <= '9' && !hasBook(part) && lastBook != "" {
			part = lastBook + " " + part
		}
		m := reference.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			return nil
		}
		lastBook = m[1]
		book := b[codes[m[1]]]
		if book == nil {
			return nil
		}
		chapter := 1
		for _, segment := range strings.Split(m[2], ",") {
			start, end, ranged := strings.Cut(strings.TrimSpace(segment), "-")
			c, v := position(start, chapter)
			last, n := c, v
			if ranged {
				last, n = position(end, c)
			}
			if c < 1 || v < 1 || n < 1 || last < c || c == last && n < v || book[last][n] == "" {
				return nil
			}
			for ; c <= last; c++ {
				limit := n
				if c < last {
					limit = 0
					for i := range book[c] {
						limit = max(limit, i)
					}
				}
				if v > limit {
					return nil
				}
				for ; v <= limit; v++ {
					text := book[c][v]
					if text == "" {
						return nil
					}
					out = append(out, VerseRef{codes[lastBook], c, v})
				}
				v = 1
			}
			chapter = last
		}
	}
	return out
}
