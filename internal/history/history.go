package history

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// maxEntries is the line count at which a cache file is compacted and rewritten.
var maxEntries = 100

// History creates a new history object which can store an array of strings.
// It deduplicates the items inside its array and writes to a append only file.
// It has all the contents of the file in memory since the history file is small.
type History struct {
	// mutex protects from appending at the same time
	mu sync.Mutex
	// once ensures that the file descriptor closure is called only once.
	once sync.Once
	// closeErr is the error that raises on close, so multiple calls return the error again.
	closeErr error
	// file is the descriptor for the file where the history is stored for persistence.
	file *os.File
	// items are the collection of deduplicated strings which need to be cached.
	// The more recent values come first in the array.
	items []string
}

// NewHistory creates a new History object.
func NewHistory(file File) (*History, error) {
	filename, err := fileName(file)
	if err != nil {
		return nil, err
	}

	filePath, err := historyPath(filename)
	if err != nil {
		return nil, err
	}

	// Create the file with the directories if it does not exist.
	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	fd, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open cache file: %w", err)
	}

	// Read the current contents of the file
	items, err := readPath(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	hist := &History{
		file:  fd,
		items: []string{},
	}
	slices.Reverse(items)
	hist.deduplicate(items)
	return hist, nil
}

// Close safely closes the file descriptor inside the history object.
func (h *History) Close() error {
	h.once.Do(func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		if h.file == nil {
			return
		}

		filename := h.file.Name()
		h.closeErr = h.file.Close()
		h.file = nil

		h.deduplicate(nil)
		slices.Reverse(h.items)
		_ = writePath(filename, h.items)
	})
	return h.closeErr
}

// Append adds a single value to the cache file.
func (h *History) Append(value string) error {
	return h.Extend([]string{value})
}

// Extend adds values as lines to the cache file.
// The more recent values should come first in the array.
func (h *History) Extend(values []string) error {
	if len(values) == 0 {
		return nil
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.deduplicate(values)
	return h.write(values)
}

// Items returns the deduplicated items.
// NOTE: Can be modified because slice is returned, not a copy.
func (h *History) Items() []string {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.items
}

// deduplicate returns an array of unique items with recency to the given values.
func (h *History) deduplicate(values []string) {
	seen := make(map[string]struct{}, len(h.items))
	newItems := make([]string, 0, maxEntries)

	if len(values) > maxEntries {
		values = values[:maxEntries]
	}

	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		newItems = append(newItems, value)
	}

	for _, item := range h.items {
		if len(newItems) >= maxEntries {
			break
		}
		if _, ok := seen[item]; ok {
			continue
		}
		newItems = append(newItems, item)
	}
	h.items = newItems
}

// write writes the file contents to the file based on the items
func (h *History) write(items []string) error {
	if len(items) == 0 {
		return nil
	}
	if h.file == nil {
		return os.ErrClosed
	}

	content := formatLines(items)
	if _, err := h.file.WriteString(content); err != nil {
		return fmt.Errorf("rewrite cache file: %w", err)
	}
	return nil
}
