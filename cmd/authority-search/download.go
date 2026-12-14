package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Limit the queries to saint/canonization categories (P411) and people with
// a feast day (P841). This is a discovery set, not a complete Wikidata dump.
var conditions = []string{
	"?id wdt:P411 ?status . VALUES ?status { wd:Q43115 wd:Q108801814 wd:Q3332786 wd:Q2993173 wd:Q4377390 wd:Q619869 wd:Q123110154 wd:Q12774503 wd:Q18344276 wd:Q4411339 wd:Q51619 wd:Q2032316 wd:Q2354129 wd:Q108803172 wd:Q4291360 wd:Q16745627 wd:Q4087714 wd:Q401642 wd:Q1349880 }",
	"?id wdt:P841 ?day . ?id wdt:P31 wd:Q5 .",
	"?id wdt:P411 ?status . VALUES ?status {wd:Q3464126 wd:Q2369287}",
}

const query = `SELECT DISTINCT ?id ?en ?sr ?ru ?death ?lc ?rev WHERE { %s
 OPTIONAL{?id rdfs:label ?en FILTER(lang(?en)="en")}
 OPTIONAL{?id rdfs:label ?sr FILTER(lang(?sr)="sr")}
 OPTIONAL{?id rdfs:label ?ru FILTER(lang(?ru)="ru")}
 OPTIONAL{?id wdt:P570 ?death}
 OPTIONAL{?id wdt:P244 ?lc}
 ?id schema:version ?rev . }`

func download(cache string) error {
	if err := os.MkdirAll(cache, 0755); err != nil {
		return err
	}
	for i, where := range conditions {
		file := filepath.Join(cache, fmt.Sprintf("saints-wd%d.json", i))
		if _, err := os.Stat(file); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		if i > 0 {
			time.Sleep(6 * time.Second)
		}
		params := url.Values{"query": {fmt.Sprintf(query, where)}, "format": {"json"}}
		if err := snapshot("https://query.wikidata.org/sparql?"+params.Encode(), file); err != nil {
			return err
		}
	}
	return nil
}
func snapshot(endpoint, file string) error {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "OrthodoxCalendar/1.0 (https://github.com/joecorall/oc)")
	client := http.Client{Timeout: 3 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Wikidata: %s", resp.Status)
	}
	tmp := file + ".tmp"
	defer os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err = io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	f, err = os.Open(tmp)
	if err != nil {
		return err
	}
	err = (&queue{}).wikidata(f)
	f.Close()
	if err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
