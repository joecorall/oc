// Package eastern describes the public daily calendar separately from the
// monthly headline and fast. Dates are civil ISO dates, never recurrences.
package eastern

type Day struct {
	Commemorations []string
	// Holy Trinity file identifiers are references, not permission to copy text.
	Lives         map[string][]string `json:",omitempty"`
	Readings      []Reading
	FastException string `json:",omitempty"`
}

type Reading struct {
	Reference string
	Service   string `json:",omitempty"`
	Source    string `json:",omitempty"`
}
