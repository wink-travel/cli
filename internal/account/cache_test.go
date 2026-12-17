package account

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/config"
)

const cachedID = "0b9f2c64-1d3e-4a5b-8c7d-9e0f1a2b3c4d"

func TestReadCacheDropsWhatIsNotAnID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "completion", "accounts-default.json")
	now := time.Now()
	c := Cache{LoginID: "l", Fetched: now, List: []CachedEntry{
		{ID: cachedID, UniqueID: "ok"}, {ID: "x; rm -rf ~", UniqueID: "bad"}, {ID: ""},
	}}
	if err := c.Write(path); err != nil {
		t.Fatal(err)
	}
	got, ok := ReadCache(path, "l", config.Hosts{}, now)
	if !ok || len(got.List) != 1 || got.List[0].ID != cachedID {
		t.Errorf("got %+v, %v", got, ok)
	}
}

func TestBackoffIsShortLived(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts-default.json")
	now := time.Now()
	if err := NewBackoff("l", config.Hosts{}, now).Write(path); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadCache(path, "l", config.Hosts{}, now.Add(BackoffLife-time.Second)); !ok || len(got.List) != 0 {
		t.Errorf("within the backoff: %+v, %v", got, ok)
	}
	if _, ok := ReadCache(path, "l", config.Hosts{}, now.Add(BackoffLife+time.Second)); ok {
		t.Error("used after the backoff")
	}
}
