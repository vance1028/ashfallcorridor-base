package airspace

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

type Store struct {
	mu                  sync.Mutex
	sensor_certificates map[string]SensorCertificate
	stations            map[string]Station
	ash_advisories      map[string]AshAdvisory
	callbacks           map[string]Callback
	idempotency         map[string][]byte
	sessions            map[string]Session
	events              []Event
}

func NewStore() *Store {
	return &Store{
		sensor_certificates: make(map[string]SensorCertificate),
		stations:            make(map[string]Station),
		ash_advisories:      make(map[string]AshAdvisory),
		callbacks:           make(map[string]Callback),
		idempotency:         make(map[string][]byte),
		sessions:            make(map[string]Session),
	}
}

func (s *Store) PutSensorCertificate(sensor_certificate SensorCertificate) error {
	if sensor_certificate.ID == "" || sensor_certificate.TenantID == "" {
		return fmt.Errorf("sensor_certificate identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sensor_certificates[sensor_certificate.ID] = CloneSensorCertificate(sensor_certificate)
	return nil
}

func (s *Store) SensorCertificate(id string) (SensorCertificate, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sensor_certificate, ok := s.sensor_certificates[id]
	return CloneSensorCertificate(sensor_certificate), ok
}

func (s *Store) PutStation(station Station) error {
	if station.ID == "" || station.TenantID == "" {
		return fmt.Errorf("station identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stations[station.ID] = station
	return nil
}

func (s *Store) Station(id string) (Station, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	station, ok := s.stations[id]
	return station, ok
}

func (s *Store) PutAshAdvisory(ash_advisory AshAdvisory) error {
	if ash_advisory.ID == "" || ash_advisory.TenantID == "" {
		return fmt.Errorf("ash_advisory identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ash_advisories[ash_advisory.ID] = CloneAshAdvisory(ash_advisory)
	return nil
}

func (s *Store) AshAdvisory(id string) (AshAdvisory, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ash_advisory, ok := s.ash_advisories[id]
	return CloneAshAdvisory(ash_advisory), ok
}

func (s *Store) UpdateAshAdvisory(id string, expected int64, update func(*AshAdvisory) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ash_advisory, ok := s.ash_advisories[id]
	if !ok {
		return fmt.Errorf("ash_advisory not found: %w", ErrConflict)
	}
	if ash_advisory.Version != expected {
		return fmt.Errorf("ash_advisory version changed: %w", ErrConflict)
	}
	if err := update(&ash_advisory); err != nil {
		return err
	}
	ash_advisory.Version++
	s.ash_advisories[id] = CloneAshAdvisory(ash_advisory)
	return nil
}

func (s *Store) RecordCallback(callback Callback) (bool, error) {
	key, err := CallbackKey(callback)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.callbacks[key]; exists {
		return false, nil
	}
	s.callbacks[key] = callback
	return true, nil
}

func (s *Store) SaveIdempotent(key string, body []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.idempotency[key]; exists {
		return false
	}
	s.idempotency[key] = append([]byte(nil), body...)
	return true
}

func (s *Store) Idempotent(key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.idempotency[key]
	return append([]byte(nil), value...), ok
}

func (s *Store) PutSession(session Session) error {
	if session.Token == "" || session.TenantID == "" || session.UserID == "" {
		return fmt.Errorf("session identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.Token] = session
	return nil
}

func (s *Store) Session(token string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	return session, ok
}

func (s *Store) RevokeSession(token string, at time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	if !ok || session.RevokedAt != nil {
		return false
	}
	session.RevokedAt = &at
	s.sessions[token] = session
	return true
}

func (s *Store) AppendEvent(event Event) error {
	if event.TenantID == "" || event.RequestID == "" || event.ObjectID == "" || event.Action == "" {
		return fmt.Errorf("audit correlation is incomplete: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return nil
}

func (s *Store) QueryStations(query Query) Page[Station] {
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := make([]Station, 0)
	for _, station := range s.stations {
		if station.TenantID != query.TenantID || query.Class != "" && station.Class != query.Class {
			continue
		}
		filtered = append(filtered, station)
	}
	slices.SortFunc(filtered, func(left, right Station) int { return compareString(left.ID, right.ID) })
	total := len(filtered)
	start := min(max(query.Offset, 0), total)
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	end := min(start+limit, total)
	return Page[Station]{Items: CloneStations(filtered[start:end]), Total: total}
}

func compareString(left, right string) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}
