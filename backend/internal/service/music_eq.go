package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/pkg/autoeq"
)

const (
	// The AutoEq list changes a few times a month.
	headphoneIndexTTL = 24 * time.Hour
	// After a failed download the old list is used this long before trying again.
	headphoneIndexRetry = 10 * time.Minute
	maxHeadphoneResults = 50
)

// headphoneEQSource reads headphone EQ profiles (AutoEq).
type headphoneEQSource interface {
	Index(ctx context.Context) ([]autoeq.Headphone, error)
	Profile(ctx context.Context, path string) (*autoeq.Profile, error)
}

// headphoneIndex keeps the AutoEq list, downloaded once a day.
type headphoneIndex struct {
	mu      sync.Mutex
	list    *headphoneList
	expires time.Time
}

// headphoneList is one download of the AutoEq list. It isn't changed
// afterwards (a refresh replaces it), so it is read without a lock.
type headphoneList struct {
	all   []autoeq.Headphone
	keys  []string // searchKey of each name
	paths map[string]bool
}

// SetHeadphoneEQ enables headphone EQ profiles.
func (s *MusicService) SetHeadphoneEQ(src headphoneEQSource) {
	if isNilInterface(src) {
		s.headphoneEQ = nil
		return
	}
	s.headphoneEQ = src
}

// SearchHeadphones returns up to 50 headphones whose name holds every word of
// query, ignoring case, spaces and punctuation ("hd650" finds "HD 650").
func (s *MusicService) SearchHeadphones(ctx context.Context, query string) ([]autoeq.Headphone, error) {
	var words []string
	for _, w := range strings.Fields(query) {
		if k := searchKey(w); k != "" {
			words = append(words, k)
		}
	}
	if len(words) == 0 {
		return []autoeq.Headphone{}, nil
	}
	list, err := s.loadHeadphones(ctx)
	if err != nil {
		return nil, err
	}
	found := []autoeq.Headphone{}
	for i, key := range list.keys {
		if containsAll(key, words) {
			found = append(found, list.all[i])
			if len(found) == maxHeadphoneResults {
				break
			}
		}
	}
	return found, nil
}

// HeadphoneProfile returns the EQ profile of a headphone of the AutoEq list.
// Only listed paths are downloaded, so the server can't be made to fetch
// anything else.
func (s *MusicService) HeadphoneProfile(ctx context.Context, path string) (*autoeq.Profile, error) {
	list, err := s.loadHeadphones(ctx)
	if err != nil {
		return nil, err
	}
	if !list.paths[path] {
		return nil, musicerr.HeadphoneNotFound()
	}
	p, err := s.headphoneEQ.Profile(ctx, path)
	if errors.Is(err, autoeq.ErrNotFound) {
		return nil, musicerr.HeadphoneNotFound()
	}
	if err != nil {
		log.Printf("music: headphone EQ %q: %v", path, err)
		return nil, musicerr.HeadphoneEQUnavailable()
	}
	return p, nil
}

// loadHeadphones returns the AutoEq list. When a new download fails, the
// previous list stays in use.
func (s *MusicService) loadHeadphones(ctx context.Context) (*headphoneList, error) {
	if s.headphoneEQ == nil {
		return nil, musicerr.HeadphoneEQUnavailable()
	}
	ix := &s.headphones
	ix.mu.Lock()
	defer ix.mu.Unlock()
	if ix.list != nil && time.Now().Before(ix.expires) {
		return ix.list, nil
	}

	// Typing on cancels the search that started the download; the download
	// carries on for the next one.
	all, err := s.headphoneEQ.Index(context.WithoutCancel(ctx))
	if err != nil {
		log.Printf("music: headphone EQ list: %v", err)
		if ix.list == nil {
			return nil, musicerr.HeadphoneEQUnavailable()
		}
		ix.expires = time.Now().Add(headphoneIndexRetry)
		return ix.list, nil
	}
	list := &headphoneList{all: all, keys: make([]string, len(all)), paths: make(map[string]bool, len(all))}
	for i, h := range all {
		list.keys[i] = searchKey(h.Name)
		list.paths[h.Path] = true
	}
	ix.list, ix.expires = list, time.Now().Add(headphoneIndexTTL)
	return list, nil
}

// searchKey lowercases s and keeps only its letters and digits.
func searchKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func containsAll(s string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(s, w) {
			return false
		}
	}
	return true
}
