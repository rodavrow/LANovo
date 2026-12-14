package arbitration

import (
	"path/filepath"
	"testing"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/LANovo/internal/config"
)

func TestScreenSaveRepublishesTheWaitToHomeAssistant(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	c := Setting.Controls()
	entities.Store(c)
	t.Cleanup(func() { entities.Store(nil) })
	wait, ok := c.Entity("arbitration_wait").(*esphome.Number)
	if !ok {
		t.Fatal("no arbitration_wait number entity")
	}
	w := Setting.Read()
	w.Arbitration = 300

	if err := Setting.Save(w); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if got := wait.Get(); got != 300 {
		t.Errorf("Home Assistant sees a wait of %v ms, want the saved 300", got)
	}
}

func TestSaveBeforeTheEntitiesExistStillSaves(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	entities.Store(nil)
	w := schema.Wake{Arbitration: 150, ArbitrationOffset: 4}

	if err := Setting.Save(w); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if got := config.Get().Wake; got.Arbitration != 150 || got.ArbitrationOffset != 4 {
		t.Errorf("saved wait %d offset %d, want 150 and 4", got.Arbitration, got.ArbitrationOffset)
	}
}
