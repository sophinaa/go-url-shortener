package storage

import (
    "encoding/json"
    "errors"
    "io/fs"
    "os"
    "path/filepath"
    "sync"
)

// Store provides the persistence contract required by the service layer.
type Store interface {
    Get(code string) (string, bool)
    LookupURL(url string) (string, bool)
    Save(code, url string) error
}

// FileStore keeps data in-memory and syncs it to disk in a JSON file.
type FileStore struct {
    path      string
    mu        sync.RWMutex
    urlByCode map[string]string
    codeByURL map[string]string
}

// NewFileStore loads links from disk, creating the file if necessary.
func NewFileStore(path string) (*FileStore, error) {
    store := &FileStore{
        path:      path,
        urlByCode: map[string]string{},
        codeByURL: map[string]string{},
    }

    if err := store.load(); err != nil {
        return nil, err
    }

    return store, nil
}

func (s *FileStore) load() error {
    file, err := os.Open(s.path)
    if err != nil {
        if errors.Is(err, fs.ErrNotExist) {
            return nil
        }
        return err
    }
    defer file.Close()

    snapshot := struct {
        URLByCode map[string]string `json:"url_by_code"`
        CodeByURL map[string]string `json:"code_by_url"`
    }{}

    if err := json.NewDecoder(file).Decode(&snapshot); err != nil {
        return err
    }

    if snapshot.URLByCode != nil {
        s.urlByCode = snapshot.URLByCode
    }
    if snapshot.CodeByURL != nil {
        s.codeByURL = snapshot.CodeByURL
    } else {
        s.codeByURL = make(map[string]string, len(s.urlByCode))
        for code, url := range s.urlByCode {
            s.codeByURL[url] = code
        }
    }

    return nil
}

// Save writes the mapping to disk.
func (s *FileStore) Save(code, url string) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    s.urlByCode[code] = url
    s.codeByURL[url] = code

    return s.persistLocked()
}

// Get fetches the URL for a given short code.
func (s *FileStore) Get(code string) (string, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    url, ok := s.urlByCode[code]
    return url, ok
}

// LookupURL returns the existing code for a URL if it was already shortened.
func (s *FileStore) LookupURL(url string) (string, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    code, ok := s.codeByURL[url]
    return code, ok
}

func (s *FileStore) persistLocked() error {
    snapshot := struct {
        URLByCode map[string]string `json:"url_by_code"`
        CodeByURL map[string]string `json:"code_by_url"`
    }{
        URLByCode: s.urlByCode,
        CodeByURL: s.codeByURL,
    }

    if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
        return err
    }

    tempFile := s.path + ".tmp"
    file, err := os.Create(tempFile)
    if err != nil {
        return err
    }

    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")
    if err := encoder.Encode(&snapshot); err != nil {
        file.Close()
        os.Remove(tempFile)
        return err
    }

    if err := file.Close(); err != nil {
        os.Remove(tempFile)
        return err
    }

    return os.Rename(tempFile, s.path)
}
