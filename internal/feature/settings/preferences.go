package settings

import (
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
	"github.com/ygelfand/libcountertop/pkg/settings/storage"

	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/wakeword"
)

func preferences() sharedsettings.Preferences {
	return sharedsettings.Preferences{
		Screen:  config.ScreenSection,
		Clock:   config.ClockSection,
		Idle:    config.IdleSection,
		Visual:  config.VisualSection,
		Poster:  config.PosterSection,
		Weather: config.WeatherSection,
		Wake:    publishing(config.WakeSection, func() { wakeword.Get().Publish() }),
		Call:    config.CallSection,
	}
}

// publishing makes a section call saved after each successful save.
// The settings screen saves wake word settings straight to the config; without this,
// Home Assistant keeps the old values and writes them back when an automation sets them.
func publishing(section storage.Section[schema.Wake], saved func()) storage.Section[schema.Wake] {
	return publishingSection{Section: section, saved: saved}
}

type publishingSection struct {
	storage.Section[schema.Wake]
	saved func()
}

func (s publishingSection) Update(change func(*schema.Wake)) error {
	if err := s.Section.Update(change); err != nil {
		return err
	}
	s.saved()
	return nil
}
