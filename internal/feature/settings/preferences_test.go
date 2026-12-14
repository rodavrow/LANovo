package settings

import (
	"errors"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

type fakeWakeSection struct {
	value schema.Wake
	err   error
}

func (f *fakeWakeSection) Read() schema.Wake { return f.value }

func (f *fakeWakeSection) Update(change func(*schema.Wake)) error {
	if f.err != nil {
		return f.err
	}
	change(&f.value)
	return nil
}

func TestPublishingSavesThenPublishes(t *testing.T) {
	inner := &fakeWakeSection{value: schema.Wake{Words: []schema.WakeWord{{}, {Threshold: 0.99}}}}
	var seen float64
	section := publishing(inner, func() { seen = inner.value.Words[1].Threshold })

	err := section.Update(func(w *schema.Wake) { w.Words[1].Threshold = 0.5 })

	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if seen != 0.5 {
		t.Errorf("published threshold = %v, want the saved 0.5", seen)
	}
}

func TestPublishingSkipsPublishWhenSaveFails(t *testing.T) {
	inner := &fakeWakeSection{err: errors.New("disk full")}
	published := false
	section := publishing(inner, func() { published = true })

	err := section.Update(func(*schema.Wake) {})

	if !errors.Is(err, inner.err) {
		t.Errorf("Update error = %v, want %v", err, inner.err)
	}
	if published {
		t.Error("published after a failed save")
	}
}

func TestPublishingReadsThroughToTheSection(t *testing.T) {
	inner := &fakeWakeSection{value: schema.Wake{Words: []schema.WakeWord{{Threshold: 0.72}}}}

	got := publishing(inner, func() {}).Read()

	if got.Words[0].Threshold != 0.72 {
		t.Errorf("Read threshold = %v, want 0.72", got.Words[0].Threshold)
	}
}
