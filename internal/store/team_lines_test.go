package store

import (
	"aigw-cli/internal/domain"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestTeamManifestKeepsOneFamilyPerCuratedLine(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	// The owner's rule of 2026-11-13: each Anthropic, OpenAI and Google product
	// line keeps only its newest model, so a successor such as GPT-6.2 Astra
	// replaces GPT-6 Astra instead of joining it. The owner's word of
	// 2026-11-18 makes the rule per provider, since providers list a successor
	// at different times: a provider keeps a line's older model until the
	// newer one qualifies there.
	// A family of those vendors that names no line fails too: skipping it would
	// let gpt-7, or a dated gpt-6.2-astra-1120, stand beside the line it replaces.
	line := regexp.MustCompile(`^(?:(claude)-([a-z]+)-\d|(gpt)-\d[\d.]*-([a-z]+)(?:-|$)|(gemini)-(?:\d[\d.]*-)?([a-z]+)(?:-|$))`)
	// The vendor word counts wherever it stands and however it is spelled, so
	// GPT-6.2-astra, gpt_6.2-astra or openai-gpt-6.2-astra cannot slip past.
	curated := regexp.MustCompile(`(?i)claude|gpt|gemini`)
	lineOf := func(family string) (string, bool) {
		match := line.FindStringSubmatch(family)
		if match == nil {
			if curated.MatchString(family) {
				t.Errorf("family %s of a curated vendor names no product line", family)
			}
			return "", false
		}
		return match[1] + match[3] + match[5] + "/" + match[2] + match[4] + match[6], true
	}
	lines := map[string]string{}
	for family := range manifest.Families {
		if key, curatedLine := lineOf(family); curatedLine {
			lines[key] = family
		}
	}
	// Each provider holds one family per line.
	held := map[string]string{}
	for routeID, route := range manifest.Models {
		key, curatedLine := lineOf(route.Family)
		if !curatedLine {
			continue
		}
		slot := route.Provider + " " + key
		if previous, taken := held[slot]; taken && previous != route.Family {
			t.Errorf("provider %s holds both %s and %s of line %s (%s)", route.Provider, previous, route.Family, key, routeID)
		}
		held[slot] = route.Family
	}
	want := []string{
		"claude/fable", "claude/haiku", "claude/opus", "claude/sonnet",
		"gemini/carbon", "gemini/helium", "gemini/neon",
		"gpt/astra", "gpt/luna", "gpt/sol", "gpt/terra",
	}
	if got := slices.Sorted(maps.Keys(lines)); !slices.Equal(got, want) {
		t.Errorf("curated lines = %v, want %v", got, want)
	}
	// A successor filed as a model of the family it replaces would join the
	// line unseen: a curated family's wire identity holds every word of the
	// family's own id in order, with at most a channel's words added (DMXAPI's
	// -cdx, Suhe.AI's codex- or claude-code-), so a changed version fails.
	carries := func(id, family string) bool {
		words := strings.Split(family, "-")
		for word := range strings.SplitSeq(id, "-") {
			if len(words) > 0 && word == words[0] {
				words = words[1:]
			}
		}
		return len(words) == 0
	}
	for routeID, route := range manifest.Models {
		if line.MatchString(route.Family) && !carries(route.ID, route.Family) {
			t.Errorf("model %s of curated family %s carries another identity", routeID, route.Family)
		}
	}
}

func TestTeamManifestGPTProviderModelsFollowInferenceEvidence(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	want := map[string][]string{
		// GPT-6.2 Astra and Sol passed all three Hermes turns on every provider on
		// 2026-11-18 and replaced GPT-6 Astra and GPT-6.1 Sol.
		"gpt-6.2-sol": {"aihubmix", "dmxapi", "ucloud"},
		// DMXAPI's plain Terra passed the resumed tool turn on 2026-11-12; its CDX
		// and SSVIP channels are separate wire identities.
		"gpt-6.1-terra": {"aihubmix", "dmxapi", "ucloud"},
		// GPT-6.3 Astra replaced GPT-6.2 Astra on dmxapi, ucloud and aihubmix on 2026-12-15,
		// and on suheai on 2026-12-17.
		"gpt-6.3-astra": {"aihubmix", "dmxapi", "suheai", "ucloud"},
		// GPT-6 Luna passed all three Hermes turns on every provider on
		// 2026-11-13.
		"gpt-6-luna": {"aihubmix", "dmxapi", "ucloud"},
	}
	for model, accounts := range want {
		for _, account := range accounts {
			id := account + "/" + model
			route, ok := teamModel(t, manifest, id)
			if !ok || route.Provider != account || route.Family != model || route.ID != model ||
				!slices.Equal(route.AdmittedProtocols(), []domain.EndpointProtocol{domain.ProtocolResponses}) {
				t.Errorf("verified GPT Route %q = %+v", id, route)
			}
		}
	}
}

func TestTeamManifestFrontierRefreshUsesQualifiedProviderProtocols(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	want := map[string]struct {
		model     string
		wire      string
		protocols []domain.EndpointProtocol
	}{
		// Gemini Helium was qualified on Responses on 2026-12-20 and on Anthropic Messages (Claude Code)
		// and Hermes on 2026-12-22; UCloud's listing of it was not qualified in that refresh.
		"dmxapi/gemini-helium":     {"gemini-helium", "gemini-helium", []domain.EndpointProtocol{domain.ProtocolAnthropic, domain.ProtocolResponses}},
		"dmxapi/gemini-helium-ant": {"gemini-helium", "gemini-helium-ant", []domain.EndpointProtocol{domain.ProtocolAnthropic, domain.ProtocolResponses}},
		"aihubmix/gemini-helium":   {"gemini-helium", "gemini-helium", []domain.EndpointProtocol{domain.ProtocolAnthropic, domain.ProtocolResponses}},
		"dmxapi/hy4":               {"hy4", "hy4", []domain.EndpointProtocol{domain.ProtocolResponses}},
		"aihubmix/hy4":             {"hy4", "hy4", []domain.EndpointProtocol{domain.ProtocolChat}},
		"dmxapi/LongCat-2.5":       {"longcat-2.5", "LongCat-2.5", []domain.EndpointProtocol{domain.ProtocolResponses}},
	}
	for id, expected := range want {
		route, ok := teamModel(t, manifest, id)
		if !ok || route.Family != expected.model || route.ID != expected.wire ||
			!slices.Equal(route.AdmittedProtocols(), expected.protocols) {
			t.Errorf("qualified frontier Route %q = %+v, want %+v", id, route, expected)
		}
	}
	if route, held := teamModel(t, manifest, "ucloud/gemini-helium"); held {
		t.Errorf("unqualified ucloud gemini-helium Route %+v was admitted", route)
	}
	for _, superseded := range []string{"aihubmix/gemini-3.8-flash", "dmxapi/gemini-3.8-flash", "ucloud/gemini-3.8-flash",
		"dmxapi/hy4-preview", "dmxapi/longcat-2.5-preview", "dmxapi/doubao-seed-2-1-pro-260628", "dmxapi/step-5-preview",
		"aihubmix/gemini-4-argon", "dmxapi/gemini-4-argon", "dmxapi/gemini-4-argon-ssvip", "ucloud/gemini-4-argon",
		"aihubmix/gemini-4-hydrogen", "dmxapi/gemini-4-hydrogen", "dmxapi/gemini-4-hydrogen-ant", "dmxapi/gemini-4-hydrogen-ssvip",
		"ucloud/gemini-4-hydrogen"} {
		if _, retained := teamModel(t, manifest, superseded); retained {
			t.Errorf("superseded Route %q remains in the shipped manifest", superseded)
		}
	}
}
