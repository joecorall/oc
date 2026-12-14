package main

// The static reader needs the service titles once. The full source URLs,
// CLI audit fields and parish-specific appointments remain in their own records.
type pageDay struct {
	Date, Fixed, Cycle, Pascha          string
	Tone                                int
	Morning, Evening, Matins, Authority string
	Projected                           bool
	Witness
	General, Extra                               []Lesson
	Readings                                     []Reading
	FixedServices, MovableServices, ToneServices []string
}

func pageDays(days []Day) []pageDay {
	out := make([]pageDay, len(days))
	titles := func(docs []Document) []string {
		var result []string
		for _, doc := range docs {
			result = append(result, doc.Title)
		}
		return result
	}
	for i, d := range days {
		out[i] = pageDay{
			Date: d.Date, Fixed: d.Fixed, Cycle: d.Cycle, Pascha: d.Pascha, Tone: d.Tone,
			Morning: d.Morning, Evening: d.Evening, Matins: d.Matins, Authority: d.Authority,
			Projected: d.Projected, Witness: d.Witness, General: d.General, Extra: d.Extra, Readings: d.Readings,
			FixedServices: titles(d.FixedServices), MovableServices: titles(d.MovableServices), ToneServices: titles(d.ToneServices),
		}
	}
	return out
}
