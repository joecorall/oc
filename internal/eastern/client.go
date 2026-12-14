package eastern

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Download is shared by the monthly and daily importers. Both Make targets
// hold the same lock, use one checkpoint and respect the same crawl policy.
func Download(path string) []byte {
	if err := os.MkdirAll(".oc-cache", 0755); err != nil {
		log.Fatal(err)
	}
	checkPolicy()
	return fetch(path)
}
func save(name string, b []byte) {
	if err := os.WriteFile(name+".tmp", b, 0644); err != nil {
		log.Fatal(err)
	}
	if err := os.Rename(name+".tmp", name); err != nil {
		log.Fatal(err)
	}
}

const (
	base = "https://www.easterndiocese.org"

	stamp  = ".oc-cache/next"
	policy = ".oc-cache/robots.txt"
	// Fail closed on any change to the reviewed policy. The specific
	// /public/jsc/ppp.php path is allowed, with Crawl-delay: 60.
	reviewed = "fcefb070cbb754eb281e9b163735916576e23c782c438373c353d60e676b3196"
	pause    = 75 * time.Second
)

var client = &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func next(t time.Time) { save(stamp, []byte(t.UTC().Format(time.RFC3339Nano))) }
func fetch(path string) []byte {
	for attempt := 0; attempt < 4; attempt++ {
		if b, err := os.ReadFile(stamp); err == nil {
			due, err := time.Parse(time.RFC3339Nano, string(b))
			if err != nil {
				log.Fatal(err)
			}
			time.Sleep(time.Until(due))
		} else if !os.IsNotExist(err) {
			log.Fatal(err)
		}
		req, err := http.NewRequest("GET", base+path, nil)
		if err != nil {
			log.Fatal(err)
		}
		req.Header.Set("User-Agent", "OrthodoxCalendar/1.0 (+https://github.com/joecorall/oc)")
		next(time.Now().Add(pause + client.Timeout))
		res, err := client.Do(req)
		delay := time.Minute * 5 << attempt
		if err == nil {
			b, readErr := io.ReadAll(io.LimitReader(res.Body, 256<<10))
			res.Body.Close()
			if res.StatusCode == 200 && readErr == nil && len(b) == 0 {
				// Retry a blank compact response using the public full view.
				path = strings.Replace(path, "trp=0", "trp=1", 1)
				readErr = io.ErrUnexpectedEOF
			}
			if res.StatusCode == 200 && readErr == nil {
				next(time.Now().Add(pause))
				return b
			}
			if res.StatusCode != 429 && res.StatusCode < 500 && readErr == nil {
				log.Fatal("stopping on ", res.Status)
			}
			if h := res.Header.Get("Retry-After"); h != "" {
				if n, e := strconv.Atoi(h); e == nil {
					delay = max(delay, time.Duration(n)*time.Second)
				} else if d, e := http.ParseTime(h); e == nil {
					delay = max(delay, time.Until(d))
				}
			}
			err = fmt.Errorf("request failed (%s, %v)", res.Status, readErr)
		}
		next(time.Now().Add(delay))
		log.Printf("%v, backing off %s", err, delay)
	}
	log.Fatal("repeated failures, stopping")
	return nil
}
func checkPolicy() {
	info, err := os.Stat(policy)
	if err != nil || time.Since(info.ModTime()) > 12*time.Hour {
		save(policy, fetch("/robots.txt"))
	}
	b, err := os.ReadFile(policy)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != reviewed {
		log.Fatal("robots.txt changed, review before continuing")
	}
}
