package localize

import (
	"hash/maphash"
	"sync"

	"golang.org/x/text/language"
)

var headerSeed = maphash.MakeSeed()

// Each set of registered languages owns its cache. Bound both the number of
// entries and the bytes retained from request headers, even with no input limit.
type cachedMatcher struct {
	matcher language.Matcher
	slots   [16]matchSlot
}

type matchSlot struct {
	mu      sync.Mutex
	entries [2]headerMatch
	next    int
}

type headerMatch struct {
	header []byte
	index  int
}

func (m *cachedMatcher) index(header string) int {
	if len(header) > 128 {
		_, index := language.MatchStrings(m.matcher, header)
		return index
	}
	slot := &m.slots[maphash.String(headerSeed, header)%uint64(len(m.slots))]
	slot.mu.Lock()
	defer slot.mu.Unlock()
	for i := range slot.entries {
		entry := &slot.entries[i]
		if string(entry.header) == header {
			return entry.index
		}
	}
	_, index := language.MatchStrings(m.matcher, header)
	entry := &slot.entries[slot.next]
	entry.header = append(entry.header[:0], header...)
	entry.index = index
	slot.next = (slot.next + 1) % len(slot.entries)
	return index
}
