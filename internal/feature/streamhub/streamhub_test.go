package streamhub

import (
	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/ygelfand/LANovo/internal/config"
)

// The component registry only publishes entities for components that have Entities().
var _ interface {
	Entities() []esphome.Entity
	Restore(config.Config)
} = componentService{}
