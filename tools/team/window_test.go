package main

import (
	"testing"

	"aigw-cli/internal/domain"
)

// TestDeriveCarriesTheDeclaredWindow verifies that a family's declared window
// becomes each of its emission's context window, and that a family with none
// keeps the default.
func TestDeriveCarriesTheDeclaredWindow(t *testing.T) {
	curation := fixtureCuration()
	curation.Families[0].Window, curation.Families[0].WindowSource = 256_000, "Example documentation"
	declared, err := Derive(curation, fixtureObservation("gpt-6.2-sol"))
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if len(declared.Models) != 1 || declared.Models[0].Window != 256_000 {
		t.Fatalf("models = %v, want one model at the declared window 256000", declared.Models)
	}
	curation.Families[0].Window, curation.Families[0].WindowSource = 0, ""
	plain, err := Derive(curation, fixtureObservation("gpt-6.2-sol"))
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if len(plain.Models) != 1 || plain.Models[0].Window != domain.DefaultContextWindow {
		t.Fatalf("models = %v, want one model at the default window %d", plain.Models, domain.DefaultContextWindow)
	}
}

// TestValidateRefusesAnUnusableWindow verifies the three refusals around a
// declared window (at or above the default, without its source, a source
// without a window), and that a window below the default with its source holds.
func TestValidateRefusesAnUnusableWindow(t *testing.T) {
	cases := []struct {
		window int
		source string
		admits bool
	}{
		{1_000_000, "a source", false},
		{1_000_001, "a source", false},
		{256_000, "", false},
		{0, "a source", false},
		{256_000, "a source", true},
	}
	for _, c := range cases {
		err := validateWindow(CurationFamily{ID: "gpt-6.2-sol", Window: c.window, WindowSource: c.source})
		if (err == nil) != c.admits {
			t.Errorf("validateWindow(%d, %q) = %v, want admitted %v", c.window, c.source, err, c.admits)
		}
	}
}
