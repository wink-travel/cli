package account

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/fsutil"
)

// CacheLife is how long a cached list of accounts is used.
const CacheLife = 5 * time.Minute

// Cache is the list of accounts that shell completion offers, kept for one profile. It holds no
// token.
type Cache struct {
	// LoginID and Hosts say whose list it is: another login, or other servers, do not get it.
	LoginID string        `json:"loginId"`
	Hosts   config.Hosts  `json:"hosts"`
	Fetched time.Time     `json:"fetched"`
	List    []CachedEntry `json:"accounts"`
}

// CachedEntry is what completion needs of an account.
type CachedEntry struct {
	ID       string `json:"id"`
	UniqueID string `json:"uniqueId"`
	Name     string `json:"name"`
}

// BackoffLife is how long a failed fetch is remembered, so that a slow or refusing platform is not
// asked again by every keystroke of Tab.
const BackoffLife = 30 * time.Second

// NewBackoff is a cache with no accounts that is used for BackoffLife only.
func NewBackoff(loginID string, hosts config.Hosts, now time.Time) Cache {
	return Cache{LoginID: loginID, Hosts: hosts, Fetched: now.Add(BackoffLife - CacheLife), List: []CachedEntry{}}
}

// NewCache keeps what completion needs of accounts. One without a usable id cannot be meant.
func NewCache(loginID string, hosts config.Hosts, now time.Time, accounts []Account) Cache {
	entries := []CachedEntry{}
	for _, a := range accounts {
		if IsID(a.ID) {
			entries = append(entries, CachedEntry{ID: a.ID, UniqueID: a.UniqueID, Name: a.Name})
		}
	}
	return Cache{LoginID: loginID, Hosts: hosts, Fetched: now, List: entries}
}

// CachePath is the file of the cache of a profile in the configuration directory dir. The name is
// that of a valid profile, so it is safe as a file name.
func CachePath(dir, profile string) string {
	return filepath.Join(dir, "completion", "accounts-"+profile+".json")
}

// ReadCache returns the cache at path, when it is of this login and these hosts and still fresh.
func ReadCache(path, loginID string, hosts config.Hosts, now time.Time) (Cache, bool) {
	content, err := fsutil.ReadFile(path)
	if err != nil {
		return Cache{}, false
	}
	var c Cache
	if json.Unmarshal(content, &c) != nil || c.LoginID != loginID || c.Hosts != hosts {
		return Cache{}, false
	}
	// One from the future is as doubtful as an old one.
	if age := now.Sub(c.Fetched); age < 0 || age >= CacheLife {
		return Cache{}, false
	}
	// The file may have been edited or damaged: what is not an id is not offered.
	kept := make([]CachedEntry, 0, len(c.List))
	for _, e := range c.List {
		if IsID(e.ID) {
			kept = append(kept, e)
		}
	}
	c.List = kept
	return c, true
}

// Write stores the cache at path, readable by its owner only.
func (c Cache) Write(path string) error {
	content, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return fsutil.ReplaceFile(path, content)
}
