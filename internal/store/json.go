package store

import "encoding/json"

func (s *Store) SaveJSON(key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.Save(key, raw)
}

func (s *Store) LoadJSON(key string, target any) (bool, error) {
	raw, ok, err := s.Load(key)
	if err != nil || !ok {
		return ok, err
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Store) SaveFloat(key string, value float64) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.Save(key, raw)
}

func (s *Store) LoadFloat(key string) (float64, bool, error) {
	var value float64
	ok, err := s.LoadJSON(key, &value)
	return value, ok, err
}

func (s *Store) SaveBool(key string, value bool) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.Save(key, raw)
}

func (s *Store) LoadBool(key string) (bool, bool, error) {
	var value bool
	ok, err := s.LoadJSON(key, &value)
	return value, ok, err
}

func (s *Store) SaveString(key, value string) error {
	return s.Save(key, []byte(value))
}

func (s *Store) LoadString(key string) (string, bool, error) {
	raw, ok, err := s.Load(key)
	if err != nil || !ok {
		return "", ok, err
	}
	return string(raw), true, nil
}
