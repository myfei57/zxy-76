package store

import "time"

type Baseline struct {
	Key     string    `json:"key"`
	Value   float64   `json:"value"`
	Version int       `json:"version"`
	At      time.Time `json:"at"`
}

func (s *Store) SaveBaseline(key string, value float64) (Baseline, error) {
	version := 1
	if current, ok, err := s.LoadBaseline(key); err != nil {
		return Baseline{}, err
	} else if ok {
		version = current.Version + 1
	}
	baseline := Baseline{Key: key, Value: value, Version: version, At: time.Now()}
	if err := s.SaveJSON("baseline."+key, baseline); err != nil {
		return Baseline{}, err
	}
	return baseline, nil
}

func (s *Store) LoadBaseline(key string) (Baseline, bool, error) {
	var baseline Baseline
	ok, err := s.LoadJSON("baseline."+key, &baseline)
	return baseline, ok, err
}
