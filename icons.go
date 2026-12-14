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
	Feast                                           string   `json:",omitempty"`
	Subjects                                        []string `json:",omitempty"`
	Lives                                           []string `json:",omitempty"`
}

type Media struct {
	Icons  map[string]*Icon
	Feasts map[string]string
}

func feastIcons(years map[int][]Feast) (*Media, error) {
	media := &Media{Feasts: map[string]string{}}
	load("data/icons.json", &media.Icons)
	for id, icon := range media.Icons {
		if !entityID.MatchString(id) || icon.Title == "" || icon.Credit == "" || !strings.HasPrefix(icon.Source, "https://commons.wikimedia.org/wiki/File:") || icon.Rights != "Public domain" || filepath.Base(icon.File) != icon.File {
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
