package shortener

import "testing"

type memoryStore struct {
    urlByCode map[string]string
    codeByURL map[string]string
}

func newMemoryStore() *memoryStore {
    return &memoryStore{
        urlByCode: map[string]string{},
        codeByURL: map[string]string{},
    }
}

func (m *memoryStore) Get(code string) (string, bool) {
    url, ok := m.urlByCode[code]
    return url, ok
}

func (m *memoryStore) LookupURL(url string) (string, bool) {
    code, ok := m.codeByURL[url]
    return code, ok
}

func (m *memoryStore) Save(code, url string) error {
    m.urlByCode[code] = url
    m.codeByURL[url] = code
    return nil
}

type fakeGenerator struct {
    codes []string
    idx   int
}

func (f *fakeGenerator) Generate(_ string, _ int) string {
    if f.idx < len(f.codes) {
        code := f.codes[f.idx]
        f.idx++
        return code
    }
    return "default"
}

func TestShortenReturnsExistingCode(t *testing.T) {
    store := newMemoryStore()
    store.Save("abc123", "https://example.com")

    svc := NewService(store, &fakeGenerator{codes: []string{"zzz"}}, "http://localhost")

    link, err := svc.Shorten("https://example.com")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if link.Code != "abc123" {
        t.Fatalf("expected code abc123, got %s", link.Code)
    }
}

func TestShortenNormalizesInput(t *testing.T) {
    store := newMemoryStore()
    svc := NewService(store, &fakeGenerator{codes: []string{"hash01"}}, "http://sho.rt")

    link, err := svc.Shorten("example.com/page")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if link.OriginalURL != "https://example.com/page" {
        t.Fatalf("expected https://example.com/page, got %s", link.OriginalURL)
    }

    if link.ShortURL != "http://sho.rt/hash01" {
        t.Fatalf("unexpected short url: %s", link.ShortURL)
    }
}

func TestResolveUnknownCode(t *testing.T) {
    store := newMemoryStore()
    svc := NewService(store, &fakeGenerator{}, "http://sho.rt")

    if _, err := svc.Resolve("missing"); err != ErrNotFound {
        t.Fatalf("expected ErrNotFound, got %v", err)
    }
}
