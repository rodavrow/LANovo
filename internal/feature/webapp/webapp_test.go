package webapp

import (
	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/ygelfand/LANovo/internal/config"
)

// The component registry only publishes entities from a component with Entities(), and
// restores it through Restore. Without both, Home Assistant never saw the Web app's settings
// (0.0.12-dev.1796031639). This fails to compile if either goes missing.
var _ interface {
	Entities() []esphome.Entity
	Restore(config.Config)
} = componentApp{}
