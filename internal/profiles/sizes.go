package profiles

// sizes.go measures profile directories off the listing path. A Chrome profile holds thousands of
// files, so walking every one under the manager's lock made a listing take longer than its callers
// wait and blocked profile creation behind it.

import (
	"io/fs"
	"path/filepath"
	"sync"
	"time"
)

const (
	sizeMaxAge      = 10 * time.Minute
	sizeListingWait = 250 * time.Millisecond
)

type measuredSize struct {
	bytes int64
	at    time.Time
}

// profileSizes answers from what it last measured and runs at most one measuring pass at a time.
type profileSizes struct {
	measure func(dir string) int64
	mu      sync.Mutex
	known   map[string]measuredSize
	pass    chan struct{}
}

func newProfileSizes(measure func(dir string) int64) *profileSizes {
	return &profileSizes{measure: measure, known: map[string]measuredSize{}}
}

// of returns the sizes known within wait. A directory not measured yet is absent from the result,
// and the pass goes on, so a later call has it.
func (s *profileSizes) of(dirs []string, wait time.Duration) map[string]int64 {
	if pass := s.refresh(dirs); pass != nil {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-pass:
		case <-timer.C:
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	sizes := make(map[string]int64, len(dirs))
	for _, dir := range dirs {
		if size, ok := s.known[dir]; ok {
			sizes[dir] = size.bytes
		}
	}
	return sizes
}

func (s *profileSizes) refresh(dirs []string) <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pass != nil {
		return s.pass
	}

	listed := make(map[string]bool, len(dirs))
	var stale []string
	for _, dir := range dirs {
		listed[dir] = true
		if size, ok := s.known[dir]; !ok || time.Since(size.at) > sizeMaxAge {
			stale = append(stale, dir)
		}
	}
	for dir := range s.known {
		if !listed[dir] {
			delete(s.known, dir)
		}
	}
	if len(stale) == 0 {
		return nil
	}

	pass := make(chan struct{})
	s.pass = pass
	go func() {
		for _, dir := range stale {
			bytes := s.measure(dir)
			s.mu.Lock()
			s.known[dir] = measuredSize{bytes: bytes, at: time.Now()}
			s.mu.Unlock()
		}
		s.mu.Lock()
		s.pass = nil
		s.mu.Unlock()
		close(pass)
	}()
	return pass
}

func dirSizeBytes(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}
