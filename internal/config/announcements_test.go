package config

import (
	"encoding/json"
	"os"
	"testing"
)

func TestAvatarAnnouncementsStartsOff(t *testing.T) {
	fresh(t)

	if Get().Wake.AvatarAnnouncements {
		t.Error("Wake.AvatarAnnouncements is on in a fresh config, want off")
	}
}

func TestAvatarAnnouncementsSavesUnderWakeKey(t *testing.T) {
	path := fresh(t)

	if err := Set().Announcements().Avatar(true); err != nil {
		t.Fatalf("Avatar(true): %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	var saved struct {
		Wake struct {
			AvatarAnnouncements bool `json:"avatar_announcements"`
		} `json:"wake"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !saved.Wake.AvatarAnnouncements {
		t.Error("saved wake.avatar_announcements = false, want true")
	}
	if !Get().Wake.AvatarAnnouncements {
		t.Error("Get().Wake.AvatarAnnouncements = false, want true")
	}
}
