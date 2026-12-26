package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Artwork has its own identity. A feast, several subjects and multiple
// biographies can use the same image without copying the file.
type Icon struct {
	webp                                            []byte
	URI, Title, File, Credit, Source, Rights, Image string
	License                                         string   `json:",omitempty"`
	Feast                                           string   `json:",omitempty"`
	Subjects                                        []string `json:",omitempty"`
	Lives                                           []string `json:",omitempty"`
}

var iconLicenses = map[string]string{
	"CC0":          "https://creativecommons.org/publicdomain/zero/1.0/",
	"CC BY 3.0":    "https://creativecommons.org/licenses/by/3.0/",
	"CC BY-SA 2.0": "https://creativecommons.org/licenses/by-sa/2.0/",
	"CC BY-SA 2.5": "https://creativecommons.org/licenses/by-sa/2.5/",
	"CC BY-SA 3.0": "https://creativecommons.org/licenses/by-sa/3.0/",
	"CC BY-SA 4.0": "https://creativecommons.org/licenses/by-sa/4.0/",
}

type Media struct {
	Icons  map[string]*Icon
	Feasts map[string]string
}

func feastIcons(years map[int][]Feast) (*Media, error) {
	media := &Media{Feasts: map[string]string{}}
	load("data/icons.json", &media.Icons)
	for id, icon := range media.Icons {
		icon.License = iconLicenses[icon.Rights]
		if !entityID.MatchString(id) || icon.Title == "" || icon.Credit == "" || !strings.HasPrefix(icon.Source, "https://commons.wikimedia.org/wiki/File:") || (icon.Rights != "Public domain" && icon.License == "") || filepath.Base(icon.File) != icon.File {
			return nil, fmt.Errorf("missing icon or provenance for %s", id)
		}
		if icon.Feast != "" {
			if media.Feasts[icon.Feast] != "" {
				return nil, fmt.Errorf("duplicate feast icon for %s", icon.Feast)
			}
			media.Feasts[icon.Feast] = id
		}
		raw, err := os.ReadFile(filepath.Join("data/icons", icon.File))
		if err != nil {
			return nil, err
		}
		if len(raw) < 12 || string(raw[:4]) != "RIFF" || string(raw[8:12]) != "WEBP" {
			return nil, fmt.Errorf("invalid WebP for %s", id)
		}
		icon.URI = "#media/" + id
		icon.Image = "icons/" + icon.File
		icon.webp = raw
	}
	for _, feasts := range years {
		for _, f := range feasts {
			if media.Feasts[f.Name] == "" {
				return nil, fmt.Errorf("missing icon for %s", f.Name)
			}
		}
	}
	return media, nil
}
