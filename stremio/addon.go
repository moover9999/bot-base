package stremio

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// Handler is the interface addons implement to supply content.
type Handler interface {
	// GetManifest returns the addon manifest.
	GetManifest() Manifest

	// GetCatalog returns a list of meta previews for the given type and catalog id.
	// extra contains parsed key=value pairs from the URL (e.g. search, skip, genre).
	GetCatalog(catalogType, catalogID string, extra map[string]string) ([]MetaPreview, error)

	// GetMeta returns full metadata for an item.
	GetMeta(metaType, id string) (*Meta, error)

	// GetStreams returns available streams for an item.
	GetStreams(streamType, id string) ([]Stream, error)
}

// Addon wraps a Handler and serves the Stremio addon protocol over HTTP.
type Addon struct {
	handler Handler
}

// New creates an Addon from a Handler.
func New(h Handler) *Addon {
	return &Addon{handler: h}
}

// Router returns an http.ServeMux with all Stremio routes registered.
func (a *Addon) Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/manifest.json", a.cors(a.manifestHandler))
	mux.HandleFunc("/catalog/", a.cors(a.catalogHandler))
	mux.HandleFunc("/meta/", a.cors(a.metaHandler))
	mux.HandleFunc("/stream/", a.cors(a.streamHandler))
	// Health / root
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte("Stremio addon running. Install via /manifest.json"))
			return
		}
		http.NotFound(w, r)
	})
	return mux
}

// Serve starts the HTTP server on addr (e.g. ":7000").
func (a *Addon) Serve(addr string) error {
	log.Printf("Stremio addon listening on %s", addr)
	return http.ListenAndServe(addr, a.Router())
}

// cors adds the headers Stremio requires.
func (a *Addon) cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func writeError(w http.ResponseWriter, msg string, code int) {
	http.Error(w, msg, code)
}

// manifestHandler serves GET /manifest.json
func (a *Addon) manifestHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.handler.GetManifest())
}

// catalogHandler serves GET /catalog/{type}/{id}.json
// and              GET /catalog/{type}/{id}/{extra}.json
func (a *Addon) catalogHandler(w http.ResponseWriter, r *http.Request) {
	// strip leading /catalog/
	path := strings.TrimPrefix(r.URL.Path, "/catalog/")
	// remove trailing .json
	path = strings.TrimSuffix(path, ".json")

	parts := strings.SplitN(path, "/", 3)
	if len(parts) < 2 {
		writeError(w, "invalid catalog path", http.StatusBadRequest)
		return
	}

	catalogType := parts[0]
	catalogID := parts[1]

	extra := map[string]string{}
	if len(parts) == 3 {
		// extra segment: key=value pairs separated by &, URL-encoded as key%3Dvalue
		// Stremio encodes extras as "key=value" segments joined by "&" then URL-path-encoded,
		// but typically arrives as the raw segment. Parse both ways.
		for _, pair := range strings.Split(parts[2], "&") {
			kv := strings.SplitN(pair, "=", 2)
			if len(kv) == 2 {
				extra[kv[0]] = kv[1]
			}
		}
	}
	// Also honour query string extras (useful during development).
	for k, vs := range r.URL.Query() {
		if len(vs) > 0 {
			extra[k] = vs[0]
		}
	}

	metas, err := a.handler.GetCatalog(catalogType, catalogID, extra)
	if err != nil {
		log.Printf("GetCatalog error: %v", err)
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if metas == nil {
		metas = []MetaPreview{}
	}
	writeJSON(w, CatalogResponse{Metas: metas})
}

// metaHandler serves GET /meta/{type}/{id}.json
func (a *Addon) metaHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/meta/")
	path = strings.TrimSuffix(path, ".json")

	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 {
		writeError(w, "invalid meta path", http.StatusBadRequest)
		return
	}

	meta, err := a.handler.GetMeta(parts[0], parts[1])
	if err != nil {
		log.Printf("GetMeta error: %v", err)
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if meta == nil {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, MetaResponse{Meta: *meta})
}

// streamHandler serves GET /stream/{type}/{id}.json
func (a *Addon) streamHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/stream/")
	path = strings.TrimSuffix(path, ".json")

	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 {
		writeError(w, "invalid stream path", http.StatusBadRequest)
		return
	}

	streams, err := a.handler.GetStreams(parts[0], parts[1])
	if err != nil {
		log.Printf("GetStreams error: %v", err)
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if streams == nil {
		streams = []Stream{}
	}
	writeJSON(w, StreamResponse{Streams: streams})
}
