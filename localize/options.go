package localize

import "fmt"

// SetMaxHeaderBytes sets the header length limit on the [Default] Localizer.
func SetMaxHeaderBytes(limit int) error {
	return Default().SetMaxHeaderBytes(limit)
}

// SetMaxHeaderBytes sets the maximum Accept-Language header length in bytes.
// Oversized headers use the default language. The initial limit is 1024.
// Zero disables the limit. Negative values return an error.
func (l *Localizer) SetMaxHeaderBytes(limit int) error {
	if limit < 0 {
		return fmt.Errorf("localize: header byte limit must not be negative: %d", limit)
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	next := *l.current()
	next.maxHeaderBytes = limit
	l.snapshot.Store(&next)
	return nil
}
