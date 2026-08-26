package press

type SectionState struct {
	Section   string  `json:"section"`
	Moisture  float64 `json:"moisture"`
	Sequences int     `json:"sequences"`
}

func (d *Dewaterer) State() SectionState {
	return SectionState{
		Section:   "press",
		Moisture:  d.last,
		Sequences: d.seq,
	}
}
