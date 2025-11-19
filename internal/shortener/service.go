package shortener

import (
    "errors"
    "fmt"
    "net/url"
    "strings"

    "github.com/sophina/url-shortener/internal/storage"
)

const (
    maxAttempts = 5
    codeLength  = 8
)

// Domain errors returned to handlers.
var (
    ErrInvalidURL = errors.New("invalid url")
    ErrNotFound   = errors.New("short code not found")
)

// Service glues hashing, validation, and persistence.
type Service struct {
    store     storage.Store
    generator IDGenerator
    baseURL   string
}

// IDGenerator abstracts over concrete hash generators for easier testing.
type IDGenerator interface {
    Generate(payload string, length int) string
}

// Link represents the response payload for a shortened URL.
type Link struct {
    Code        string `json:"code"`
    ShortURL    string `json:"short_url"`
    OriginalURL string `json:"original_url"`
}

// NewService wires a service instance.
func NewService(store storage.Store, generator IDGenerator, baseURL string) *Service {
    return &Service{store: store, generator: generator, baseURL: strings.TrimSuffix(baseURL, "/")}
}

// Shorten validates and stores the mapping, reusing existing ones when present.
func (s *Service) Shorten(rawURL string) (Link, error) {
    normalized, err := normalizeURL(rawURL)
    if err != nil {
        return Link{}, ErrInvalidURL
    }

    if code, ok := s.store.LookupURL(normalized); ok {
        return s.buildLink(code, normalized), nil
    }

    for attempt := 0; attempt < maxAttempts; attempt++ {
        payload := fmt.Sprintf("%s|%d", normalized, attempt)
        code := s.generator.Generate(payload, codeLength)
        if existing, ok := s.store.Get(code); ok && existing != normalized {
            continue
        }
        if err := s.store.Save(code, normalized); err != nil {
            return Link{}, err
        }
        return s.buildLink(code, normalized), nil
    }

    return Link{}, fmt.Errorf("unable to generate unique code after %d attempts", maxAttempts)
}

// Resolve returns the original URL for a given code.
func (s *Service) Resolve(code string) (string, error) {
    if code == "" {
        return "", ErrNotFound
    }
    if url, ok := s.store.Get(code); ok {
        return url, nil
    }
    return "", ErrNotFound
}

func (s *Service) buildLink(code, url string) Link {
    return Link{
        Code:        code,
        ShortURL:    fmt.Sprintf("%s/%s", s.baseURL, code),
        OriginalURL: url,
    }
}

func normalizeURL(raw string) (string, error) {
    trimmed := strings.TrimSpace(raw)
    if trimmed == "" {
        return "", ErrInvalidURL
    }

    if !strings.Contains(trimmed, "://") {
        trimmed = "https://" + trimmed
    }

    parsed, err := url.ParseRequestURI(trimmed)
    if err != nil || parsed.Scheme == "" || parsed.Host == "" {
        return "", ErrInvalidURL
    }

    parsed.Fragment = ""
    return parsed.String(), nil
}
