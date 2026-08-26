package audit

import (
	"sort"
	"time"

	"github.com/google/uuid"

	"papermill/zxy76/internal/store"
)

type Record struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Section string    `json:"section"`
	Action  string    `json:"action"`
	Detail  string    `json:"detail"`
}

type Service struct {
	store   *store.Store
	records []Record
}

func New(st *store.Store) *Service {
	return &Service{store: st}
}

func (a *Service) Record(section, action, detail string) Record {
	record := Record{
		ID:      uuid.NewString(),
		At:      time.Now(),
		Section: section,
		Action:  action,
		Detail:  detail,
	}
	_ = a.store.SaveJSON("audit."+record.ID, record)
	a.records = append(a.records, record)
	if len(a.records) > 2000 {
		a.records = a.records[len(a.records)-2000:]
	}
	return record
}

func (a *Service) List(section string, limit int) []Record {
	var out []Record
	for _, record := range a.records {
		if section == "" || record.Section == section {
			out = append(out, record)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

func (a *Service) Restore() error {
	for _, key := range a.store.List("audit.") {
		var record Record
		ok, err := a.store.LoadJSON(key, &record)
		if err != nil {
			return err
		}
		if ok {
			a.records = append(a.records, record)
		}
	}
	sort.Slice(a.records, func(i, j int) bool {
		return a.records[i].At.Before(a.records[j].At)
	})
	return nil
}
