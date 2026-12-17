package profiles

import (
	"path/filepath"
	"testing"
	"time"
)

// The slow part of a listing is measuring. While it runs, the listing still answers and a profile
// can still be created.
func TestListingAndCreateDoNotWaitForSlowMeasuring(t *testing.T) {
	baseDir := t.TempDir()
	writeListedProfile(t, baseDir, "big")
	pm := NewProfileManager(baseDir)
	release := make(chan struct{})
	pm.sizes = newProfileSizes(func(string) int64 {
		<-release
		return 42
	})

	done := make(chan error, 1)
	go func() {
		listed, err := pm.List()
		if err == nil && (len(listed) != 1 || listed[0].DiskUsage != 0) {
			t.Errorf("listing = %+v, want the profile with no size yet", listed)
		}
		if err == nil {
			err = pm.CreateWithMeta("fresh", ProfileMeta{})
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a listing waited for the measuring")
	}

	close(release)
	big := filepath.Join(baseDir, "big")
	if size := pm.sizes.of([]string{big}, 5*time.Second)[big]; size != 42 {
		t.Fatalf("size after the pass = %d, want 42", size)
	}
}

func TestSizesForgetADirectoryNoLongerListed(t *testing.T) {
	sizes := newProfileSizes(func(string) int64 { return 1 })
	sizes.of([]string{"a", "b"}, time.Second)
	sizes.of([]string{"b"}, time.Second)

	sizes.mu.Lock()
	defer sizes.mu.Unlock()
	if _, kept := sizes.known["a"]; kept {
		t.Fatal("a directory that is gone is still remembered")
	}
}
