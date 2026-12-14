package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joecorall/oc/internal/eastern"
	"github.com/joecorall/oc/internal/snapshot"
)

// Import a trusted make snapshot archive from before the directory split.
// Read only known inputs. Never extract the old layout over the checkout.
func restoreLegacy(root string) error {
	if root == "" {
		return fmt.Errorf("missing archive directory")
	}
	for _, id := range editionIDs {
		var b bible
		load(filepath.Join(root, "data", id+".json"), &b)
		if err := writeEdition(id, b); err != nil {
			return err
		}
	}
	daily := filepath.Join(root, "data/eastern-daily.json")
	if _, err := os.Stat(daily); !os.IsNotExist(err) {
		var days map[string]eastern.Day
		load(daily, &days)
		months := map[string]bool{}
		for date := range days {
			if _, err := time.Parse(time.DateOnly, date); err != nil {
				return err
			}
			months[date[:7]] = true
		}
		for month := range months {
			if err := eastern.SaveMonth(eastern.DailyDir, month, days); err != nil {
				return err
			}
		}
	}
	files := map[string]string{
		"data/prologue.json": "data/saints/prologue.json",
		"data/lives.json":    "data/saints/rostov.json",
		"data/prayers.json":  "data/prayers.json",
		"data/services.json": "data/services.json",
	}
	for prefix, dir := range map[string]string{"data/calendar-": "data/calendar/readings/", "eastern-america-": "data/calendar/eastern-america/"} {
		paths, err := filepath.Glob(filepath.Join(root, prefix+"[0-9][0-9][0-9][0-9].json"))
		if err != nil {
			return err
		}
		for _, path := range paths {
			year := strings.TrimPrefix(path, filepath.Join(root, prefix))
			files[prefix+year] = dir + year
		}
	}
	for old, dest := range files {
		b, err := os.ReadFile(filepath.Join(root, old))
		if err != nil {
			return err
		}
		if err := snapshot.Write(dest, b); err != nil {
			return err
		}
	}
	return nil
}
