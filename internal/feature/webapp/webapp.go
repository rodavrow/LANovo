// Package webapp is the Web app tile: one configured page, full screen in the cast engine.
package webapp

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/webapp"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/chromecast"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/feature/shell"
)

var get = sync.OnceValue(func() *webapp.App {
	return webapp.Build(
		product.Get(),
		config.WebAppSection,
		chromecast.Engine(),
		widgets.NewUI(config.ScreenSection),
		shell.Get(),
	)
})

func Get() *webapp.App { return get() }

// componentApp publishes the Web app's settings to Home Assistant and restores them.
type componentApp struct{ *webapp.App }

func (a componentApp) Restore(c config.Config) { a.App.Restore(c.WebApp) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentApp { return componentApp{Get()} },
	)
}
