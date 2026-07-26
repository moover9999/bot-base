package stremio

// Manifest describes the addon to Stremio.
type Manifest struct {
	ID          string    `json:"id"`
	Version     string    `json:"version"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Logo        string    `json:"logo,omitempty"`
	Resources   []string  `json:"resources"`
	Types       []string  `json:"types"`
	Catalogs    []Catalog `json:"catalogs"`
	IDPrefixes  []string  `json:"idPrefixes,omitempty"`
	Background  string    `json:"background,omitempty"`
}

// Catalog entry inside the manifest.
type Catalog struct {
	Type  string       `json:"type"`
	ID    string       `json:"id"`
	Name  string       `json:"name"`
	Extra []ExtraParam `json:"extra,omitempty"`
}

// ExtraParam declares optional/required extra parameters (search, skip, genre…).
type ExtraParam struct {
	Name     string   `json:"name"`
	IsRequired bool   `json:"isRequired,omitempty"`
	Options  []string `json:"options,omitempty"`
}

// MetaPreview is the short form used in catalog responses.
type MetaPreview struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Poster      string   `json:"poster,omitempty"`
	Background  string   `json:"background,omitempty"`
	Description string   `json:"description,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	IMDBRating  string   `json:"imdbRating,omitempty"`
	Year        int      `json:"year,omitempty"`
}

// Meta is the full metadata object.
type Meta struct {
	MetaPreview
	Released string  `json:"released,omitempty"`
	Runtime  string  `json:"runtime,omitempty"`
	Director []string `json:"director,omitempty"`
	Cast     []string `json:"cast,omitempty"`
	Videos   []Video  `json:"videos,omitempty"`
}

// Video is used inside series Meta to list episodes.
type Video struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Season   int    `json:"season,omitempty"`
	Episode  int    `json:"episode,omitempty"`
	Released string `json:"released,omitempty"`
}

// Stream represents a single playable stream.
type Stream struct {
	// Exactly one of the following must be set.
	URL         string `json:"url,omitempty"`         // direct HTTP URL
	InfoHash    string `json:"infoHash,omitempty"`    // torrent info hash
	ExternalURL string `json:"externalUrl,omitempty"` // opens in browser

	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	// FileIdx is the file index inside a torrent (when using InfoHash).
	FileIdx     int    `json:"fileIdx,omitempty"`
}

// CatalogResponse wraps a catalog result.
type CatalogResponse struct {
	Metas []MetaPreview `json:"metas"`
}

// MetaResponse wraps a meta result.
type MetaResponse struct {
	Meta Meta `json:"meta"`
}

// StreamResponse wraps a streams result.
type StreamResponse struct {
	Streams []Stream `json:"streams"`
}
