package httpapi

import (
    "encoding/json"
    "log"
    "net/http"
    "strings"

    "github.com/sophina/url-shortener/internal/shortener"
)

// Handler exposes the HTTP endpoints used by the CLI or frontend clients.
type Handler struct {
    service *shortener.Service
    mux     *http.ServeMux
}

// NewHandler builds the routing table.
func NewHandler(service *shortener.Service) *Handler {
    h := &Handler{service: service, mux: http.NewServeMux()}
    h.mux.HandleFunc("/healthz", h.health)
    h.mux.HandleFunc("/api/shorten", h.shorten)
    h.mux.HandleFunc("/", h.home)
    return h
}

// Router exposes the configured ServeMux for the HTTP server.
func (h *Handler) Router() http.Handler {
    return h.mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
}

func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        methodNotAllowed(w, http.MethodPost)
        return
    }

    var req struct {
        URL string `json:"url"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
        return
    }

    link, err := h.service.Shorten(req.URL)
    if err != nil {
        if err == shortener.ErrInvalidURL {
            writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid url"})
            return
        }
        log.Printf("shorten error: %v", err)
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
        return
    }

    writeJSON(w, http.StatusCreated, link)
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        h.redirect(w, r)
        return
    }

    if r.Method != http.MethodGet {
        methodNotAllowed(w, http.MethodGet)
        return
    }

    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    w.Write([]byte(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8" />
  <title>URL Shortener</title>
  <style>
    :root {
      --dark-walnut: #582f0eff;
      --saddle-brown: #7f4f24ff;
      --toffee-brown: #936639ff;
      --camel: #a68a64ff;
      --khaki-beige: #b6ad90ff;
      --dry-sage: #c2c5aaff;
      --dry-sage-2: #a4ac86ff;
      --dusty-olive: #656d4aff;
      --ebony: #414833ff;
      --charcoal-brown: #333d29ff;
    }
    body {
      margin: 0;
      min-height: 100vh;
      display: flex;
      justify-content: center;
      align-items: center;
      font-family: "Inter", "Segoe UI", system-ui, sans-serif;
      background: linear-gradient(135deg, var(--charcoal-brown), var(--dusty-olive));
      color: var(--ebony);
    }
    .card {
      background: var(--khaki-beige);
      padding: 40px;
      border-radius: 20px;
      box-shadow: 0 20px 60px rgba(0, 0, 0, 0.25);
      text-align: center;
      max-width: 520px;
      width: 100%;
    }
    h1 {
      margin-bottom: 10px;
      font-size: 2.6rem;
      color: var(--dark-walnut);
    }
    p {
      margin-bottom: 30px;
      color: var(--saddle-brown);
    }
    input {
      width: 100%;
      padding: 14px 16px;
      font-size: 1rem;
      border: 2px solid var(--dry-sage-2);
      border-radius: 10px;
      margin-bottom: 16px;
      box-sizing: border-box;
      outline: none;
    }
    input:focus {
      border-color: var(--saddle-brown);
      box-shadow: 0 0 0 3px rgba(127, 79, 36, 0.2);
    }
    button {
      width: 100%;
      padding: 14px;
      font-size: 1.1rem;
      font-weight: bold;
      color: #fff;
      background: var(--dark-walnut);
      border: none;
      border-radius: 10px;
      cursor: pointer;
      transition: transform 0.1s ease, box-shadow 0.1s ease;
    }
    button:hover {
      transform: translateY(-1px);
      box-shadow: 0 10px 20px rgba(88, 47, 14, 0.3);
    }
    .result {
      margin-top: 20px;
      font-size: 1.1rem;
      font-weight: bold;
      color: var(--charcoal-brown);
    }
    a {
      color: var(--saddle-brown);
    }
  </style>
</head>
<body>
  <div class="card">
    <h1>URL Shortener</h1>
    <p>Paste a link and get a polished redirect instantly.</p>
    <input id="url-input" type="text" placeholder="https://example.com/amazing/article" />
    <button onclick="shorten()">Shorten</button>
    <div class="result" id="result"></div>
  </div>

  <script>
    async function shorten() {
      const url = document.getElementById('url-input').value;
      const resEl = document.getElementById('result');
      resEl.textContent = 'Shortening...';

      try {
        const res = await fetch('/api/shorten', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ url })
        });

        if (!res.ok) {
          const txt = await res.text();
          resEl.textContent = 'Error: ' + txt;
          return;
        }

        const data = await res.json();
        resEl.innerHTML = 'Short URL: <a href=\"' + data.short_url + '\" target=\"_blank\">' +
                          data.short_url + '</a>';
      } catch (err) {
        resEl.textContent = 'Request failed: ' + err;
      }
    }
  </script>
</body>
</html>
`))
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
    path := strings.Trim(r.URL.Path, "/")
    if idx := strings.Index(path, "/"); idx >= 0 {
        path = path[:idx]
    }
    if path == "" || strings.HasPrefix(path, "api/") {
        http.NotFound(w, r)
        return
    }

    original, err := h.service.Resolve(path)
    if err != nil {
        if err == shortener.ErrNotFound {
            http.NotFound(w, r)
            return
        }
        log.Printf("resolve error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, original, http.StatusTemporaryRedirect)
}

func methodNotAllowed(w http.ResponseWriter, method string) {
    w.Header().Set("Allow", method)
    http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(payload)
}
