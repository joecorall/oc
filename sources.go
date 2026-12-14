package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Lesson struct{ Source, Display, Description string }
type Slavic struct {
	Month, Day, Year, Tone int
	Titles, Feasts, Saints []string
	Notes                  []string `json:"service_notes"`
	Fast                   string   `json:"fast_level_desc"`
	Exception              string   `json:"fast_exception_desc"`
	Readings               []Lesson
}
type Serbian struct{ Commemorations, Fast, Source string }
type Witness struct {
	Orthocal Slavic
	Serbian  Serbian
}
type Document struct{ Title, URL string }
type Library struct {
	Lives                                        map[string][]int
	Menaion, Triodion, Pentecostarion, Octoechos map[string][]Document
}

var monthNames = strings.Fields("januar februar mart april maj jun jul avgust septembar oktobar novembar decembar")

func sourceURL(t time.Time) string {
	return fmt.Sprintf("https://crkvenikalendar.rs/%s-%d", monthNames[t.Month()-1], t.Year())
}

func fetch(url, name string) ([]byte, error) {
	if dir := os.Getenv("CACHE"); dir != "" {
		return os.ReadFile(filepath.Join(dir, name))
	}
	c := http.Client{Timeout: 45 * time.Second}
	r, e := c.Get(url)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", url, r.Status)
	}
	return io.ReadAll(r.Body)
}

var rowRE = regexp.MustCompile(`(?s)<tr id="([0-9]+)"[^>]*>(.*?)</tr>`)
var cellRE = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)

func clean(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, " "))), " ")
}
func combine(t time.Time, sr, oc []byte, out map[string]Witness) error {
	rows := rowRE.FindAllStringSubmatch(string(sr), -1)
	var sl []Slavic
	if e := json.Unmarshal(oc, &sl); e != nil {
		return e
	}
	if len(sl) != t.AddDate(0, 1, -1).Day() || len(rows) != len(sl) {
		return fmt.Errorf("missing days for %s", t)
	}
	for i, s := range sl {
		date := t.AddDate(0, 0, i)
		cells := cellRE.FindAllStringSubmatch(rows[i][2], -1)
		old := fixed(date)
		if len(cells) != 5 || clean(cells[1][1]) != strconv.Itoa(i+1) || fmt.Sprintf("%02d-%02d", s.Month, s.Day) != old || fmt.Sprintf("%02s", clean(cells[2][1])) != old[3:] || len(s.Readings) == 0 {
			return fmt.Errorf("source mismatch %s %v", date, cells)
		}
		for j, l := range s.Readings {
			if !strings.Contains(l.Display, "Composite") {
				s.Readings[j].Display = strings.ReplaceAll(l.Display, ".", ":")
			}
		}
		text := strings.TrimSpace(strings.TrimPrefix(strings.Trim(clean(cells[3][1]), " ◑◐●○⬤"), "СЛАВА"))
		out[date.Format(time.DateOnly)] = Witness{s, Serbian{text, clean(cells[4][1]), sourceURL(t)}}
	}
	return nil
}
func save(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(filepath.Dir(path), ".snapshot-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	if e = tmp.Chmod(0644); e != nil {
		tmp.Close()
		return e
	}
	if _, e = tmp.Write(append(b, '\n')); e != nil {
		tmp.Close()
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	return os.Rename(tmp.Name(), path)
}
func refreshSources(y int) error {
	out := map[string]Witness{}
	for t := jan(y); t.Year() == y; t = t.AddDate(0, 1, 0) {
		sr, e := fetch(sourceURL(t), monthNames[t.Month()-1])
		if e != nil {
			return e
		}
		oc, e := fetch(t.Format("https://orthocal.info/api/julian/2006/1/"), fmt.Sprint("oc", int(t.Month())))
		if e != nil {
			return e
		}
		if e = combine(t, sr, oc, out); e != nil {
			return e
		}
	}
	return save(fmt.Sprintf("data/calendar-%d.json", y), out)
}

var linkRE = regexp.MustCompile(`(?i)<a href="(https://st-sergius.org/services/[^"]+/([^/"]+)\.pdf)">([^<]+)</a>`)
var mmdd = regexp.MustCompile(`^\d\d-\d\d`)
var pent = regexp.MustCompile(`^[1-9][0-6]$`)
var lent = regexp.MustCompile(`^[1-7][1-7][AB]?$`)
var toneDay = regexp.MustCompile(`^[1-8]-[1-7]$`)

func services() error {
	b := Library{nil, map[string][]Document{}, map[string][]Document{}, map[string][]Document{}, map[string][]Document{}}
	pre := map[string]int{"0-10": -70, "0-27": -63, "0-36": -57, "0-36P": -57, "0-37": -56}
	for _, i := range []int{2, 4, 5, 6} {
		page, e := fetch(fmt.Sprintf("https://st-sergius.org/services%d.html", i), fmt.Sprintf("ss%d", i))
		if e != nil {
			return e
		}
		for _, m := range linkRE.FindAllStringSubmatch(string(page), -1) {
			doc := Document{clean(m[3]), m[1]}
			id := m[2]
			add := func(index map[string][]Document, key string) { index[key] = append(index[key], doc) }
			switch i {
			case 2:
				if toneDay.MatchString(id) {
					add(b.Octoechos, id)
				}
			case 4:
				if mmdd.MatchString(id) {
					add(b.Menaion, id[:5])
				}
			case 5:
				if pent.MatchString(id) {
					add(b.Pentecostarion, strconv.Itoa(int(id[0]-'1')*7+int(id[1]-'0')))
				}
			case 6:
				if off, ok := pre[id]; ok {
					add(b.Triodion, strconv.Itoa(off))
				} else if strings.HasPrefix(id, "0-4") && len(id) == 4 {
					add(b.Triodion, strconv.Itoa(-56+int(id[3]-'0')))
				} else if lent.MatchString(id) {
					add(b.Triodion, strconv.Itoa(-49+7*int(id[0]-'1')+int(id[1]-'0')))
				}
			}
		}
	}
	fmt.Println("Book coverage", len(b.Menaion), len(b.Triodion), len(b.Pentecostarion), len(b.Octoechos))
	if len(b.Menaion) < 350 || len(b.Triodion) < 59 || len(b.Pentecostarion) != 57 || len(b.Octoechos) < 50 {
		return fmt.Errorf("book index incomplete")
	}
	return save("data/services.json", b)
}

const rostov = "https://azbyka.ru/otechnik/Dmitrij_Rostovskij/zhitija-svjatykh/"

func livesIndex() error {
	raw, e := fetch(rostov, "rostov")
	if e != nil {
		return e
	}
	months := strings.Fields("января февраля марта апреля мая июня июля августа сентября октября ноября декабря")
	re := regexp.MustCompile(`<h3 class="title h3"[^>]*>([0-9]+) ([^<]+)</h3>|<a href="\./([0-9]+)">`)
	result := map[string][]int{}
	current := ""
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		if m[1] != "" {
			month := slices.Index(months, m[2]) + 1
			if month == 0 {
				return fmt.Errorf("unexpected month %s", m[2])
			}
			current = fmt.Sprintf("%02d-%02s", month, m[1])
		} else if current != "" {
			n, err := strconv.Atoi(m[3])
			if err != nil {
				return err
			}
			result[current] = append(result[current], n)
		}
	}
	if len(result) != 366 {
		return fmt.Errorf("only %d dates in lives index", len(result))
	}
	return save("data/lives.json", result)
}
