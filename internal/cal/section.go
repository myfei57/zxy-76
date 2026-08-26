package cal

type Section struct {
	target float64
}

func NewSection(target float64) *Section {
	return &Section{target: target}
}

func (s *Section) Target() float64 {
	return s.target
}

func (s *Section) Adjust(delta float64) float64 {
	s.target += delta
	return s.target
}
