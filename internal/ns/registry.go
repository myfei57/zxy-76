package ns

import "sync"

type Section struct {
	ID    string
	Name  string
	State string
	Zone  int
}

type Registry struct {
	mu        sync.RWMutex
	sections  map[string]Section
	sensorMap map[string]int
}

func NewRegistry() *Registry {
	return &Registry{
		sections:  make(map[string]Section),
		sensorMap: make(map[string]int),
	}
}

func (r *Registry) Register(section Section) {
	r.mu.Lock()
	r.sections[section.ID] = section
	r.mu.Unlock()
}

func (r *Registry) SetState(id, state string) {
	r.mu.Lock()
	if section, ok := r.sections[id]; ok {
		section.State = state
		r.sections[id] = section
	} else {
		r.sections[id] = Section{ID: id, State: state}
	}
	r.mu.Unlock()
}

func (r *Registry) Sections() []Section {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Section, 0, len(r.sections))
	for _, section := range r.sections {
		out = append(out, section)
	}
	return out
}
