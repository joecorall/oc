package eastern

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joecorall/oc/internal/snapshot"
)

const DailyDir = "data/calendar/eastern-america/daily"

// LoadDays accepts partial months so an interrupted import can resume.
func LoadDays(dir string) (map[string]Day, error) {
	days := map[string]Day{}
	files, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return days, nil
	}
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		month, ok := strings.CutSuffix(f.Name(), ".json")
		if !ok {
			continue
		}
		path := filepath.Join(dir, f.Name())
		if _, err := time.Parse("2006-01", month); err != nil {
			return nil, fmt.Errorf("invalid month file %s", path)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var part map[string]Day
		if err = json.Unmarshal(raw, &part); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if len(part) == 0 {
			return nil, fmt.Errorf("empty month %s", path)
		}
		for date, d := range part {
			if _, err := time.Parse(time.DateOnly, date); err != nil || !strings.HasPrefix(date, month+"-") || len(d.Commemorations) == 0 {
				return nil, fmt.Errorf("invalid day %q in %s", date, path)
			}
			days[date] = d
		}
	}
	return days, nil
}

func SaveMonth(dir, month string, days map[string]Day) error {
	if _, err := time.Parse("2006-01", month); err != nil {
		return err
	}
	part := map[string]Day{}
	for date, d := range days {
		if strings.HasPrefix(date, month+"-") {
			part[date] = d
		}
	}
	if len(part) == 0 {
		return fmt.Errorf("empty month %s", month)
	}
	return snapshot.JSON(filepath.Join(dir, month+".json"), part)
}
