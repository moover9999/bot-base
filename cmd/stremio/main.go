package main

import (
	"errors"
	"flag"
	"log"

	"github.com/EdwinJ0124/bot-base/stremio"
)

func main() {
	addr := flag.String("addr", ":7000", "address to listen on")
	flag.Parse()

	addon := stremio.New(&sampleAddon{})
	log.Fatal(addon.Serve(*addr))
}

// sampleAddon is a minimal demo that returns a hard-coded catalog and stream.
// Replace this with your own implementation.
type sampleAddon struct{}

func (s *sampleAddon) GetManifest() stremio.Manifest {
	return stremio.Manifest{
		ID:          "com.example.stremio-addon",
		Version:     "1.0.0",
		Name:        "My Stremio Addon",
		Description: "A sample Stremio addon built with Go",
		Resources:   []string{"catalog", "stream"},
		Types:       []string{"movie"},
		Catalogs: []stremio.Catalog{
			{
				Type: "movie",
				ID:   "sample-movies",
				Name: "Sample Movies",
				Extra: []stremio.ExtraParam{
					{Name: "search"},
					{Name: "skip"},
				},
			},
		},
		IDPrefixes: []string{"sample:"},
	}
}

func (s *sampleAddon) GetCatalog(catalogType, catalogID string, extra map[string]string) ([]stremio.MetaPreview, error) {
	if catalogType != "movie" || catalogID != "sample-movies" {
		return nil, nil
	}

	items := []stremio.MetaPreview{
		{
			ID:          "sample:1",
			Type:        "movie",
			Name:        "Big Buck Bunny",
			Description: "A large, gentle rabbit finds his peaceful forest home disrupted by a gang of mischievous rodents.",
			Poster:      "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/220px-Big_buck_bunny_poster_big.jpg",
			Genres:      []string{"Animation", "Short"},
			Year:        2008,
		},
		{
			ID:          "sample:2",
			Type:        "movie",
			Name:        "Elephants Dream",
			Description: "The first Blender Open Movie from 2006.",
			Genres:      []string{"Animation", "Short"},
			Year:        2006,
		},
	}

	// Basic search filter.
	if q, ok := extra["search"]; ok && q != "" {
		var filtered []stremio.MetaPreview
		for _, m := range items {
			if containsInsensitive(m.Name, q) {
				filtered = append(filtered, m)
			}
		}
		return filtered, nil
	}

	return items, nil
}

func (s *sampleAddon) GetMeta(metaType, id string) (*stremio.Meta, error) {
	switch id {
	case "sample:1":
		m := &stremio.Meta{}
		m.ID = "sample:1"
		m.Type = "movie"
		m.Name = "Big Buck Bunny"
		m.Description = "A large, gentle rabbit finds his peaceful forest home disrupted by a gang of mischievous rodents."
		m.Poster = "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/220px-Big_buck_bunny_poster_big.jpg"
		m.Year = 2008
		m.Runtime = "10 min"
		m.Director = []string{"Sacha Goedegebure"}
		return m, nil
	case "sample:2":
		m := &stremio.Meta{}
		m.ID = "sample:2"
		m.Type = "movie"
		m.Name = "Elephants Dream"
		m.Year = 2006
		m.Runtime = "11 min"
		return m, nil
	}
	return nil, errors.New("not found")
}

func (s *sampleAddon) GetStreams(streamType, id string) ([]stremio.Stream, error) {
	switch id {
	case "sample:1":
		return []stremio.Stream{
			{
				URL:  "http://commondatastorage.googleapis.com/gtv-videos-bucket/sample/BigBuckBunny.mp4",
				Name: "Big Buck Bunny — 360p MP4",
			},
		}, nil
	case "sample:2":
		return []stremio.Stream{
			{
				URL:  "http://commondatastorage.googleapis.com/gtv-videos-bucket/sample/ElephantsDream.mp4",
				Name: "Elephants Dream — MP4",
			},
		}, nil
	}
	return nil, nil
}

func containsInsensitive(s, substr string) bool {
	sl := []byte(s)
	subl := []byte(substr)
	for i := range sl {
		if i+len(subl) > len(sl) {
			break
		}
		match := true
		for j := range subl {
			a, b := sl[i+j], subl[j]
			if a >= 'A' && a <= 'Z' {
				a += 32
			}
			if b >= 'A' && b <= 'Z' {
				b += 32
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
