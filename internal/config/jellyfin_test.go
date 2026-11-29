package config

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

func TestJellyfinSectionSavesUnderJellyfinKey(t *testing.T) {
	path := fresh(t)
	const server = "http://jellyfin.lan:8096"

	if err := JellyfinSection.Update(func(j *schema.Jellyfin) { j.Server = server }); err != nil {
		t.Fatalf("Update: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	var saved struct {
		Jellyfin schema.Jellyfin `json:"jellyfin"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if saved.Jellyfin.Server != server {
		t.Errorf("saved jellyfin.server = %q, want %q", saved.Jellyfin.Server, server)
	}
	if got := Get().Jellyfin.Server; got != server {
		t.Errorf("Get().Jellyfin.Server = %q, want %q", got, server)
	}
}
