package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/pelletier/go-toml/v2"

	"aigw-cli/internal/domain"
)

// curationVersion is the declaration schema that this tool reads. A
// declaration of another version is refused rather than reinterpreted.
const curationVersion = 1

// Curation is manifests/curation.toml: the repository's judgment about the
// shipped team file. It names no model ID, because the observation is the only
// record of what a provider lists.
type Curation struct {
	Version         int                               `toml:"version"`
	Clients         []CurationClient                  `toml:"clients"`
	Providers       []CurationProvider                `toml:"providers"`
	Families        []CurationFamily                  `toml:"families"`
	Recommendations map[string]CurationRecommendation `toml:"recommendations"`
}

// CurationClient is one client that the shipped file recommends models to,
// with the protocols that client speaks.
type CurationClient struct {
	ID        string   `toml:"id"`
	Protocols []string `toml:"protocols"`
}

// CurationProvider is one provider of the shipped file. Its endpoint and
// balance probe are declaration, not catalog fact.
type CurationProvider struct {
	ID        string            `toml:"id"`
	Label     string            `toml:"label"`
	Balance   *CurationBalance  `toml:"balance"`
	Endpoints map[string]string `toml:"endpoints"`
}

// CurationBalance is a provider's balance probe.
type CurationBalance struct {
	Kind    string `toml:"kind"`
	BaseURL string `toml:"base_url"`
}

// CurationFamily is one curated line, and Holds names, per provider, where the
// line is held and on which protocols. Naming a provider is what holds the line
// there.
type CurationFamily struct {
	ID           string         `toml:"id"`
	Label        string         `toml:"label"`
	Auxiliary    string         `toml:"auxiliary"`
	Window       int            `toml:"window,omitempty"`
	WindowSource string         `toml:"window_source,omitempty"`
	Holds        []CurationHold `toml:"holds"`
}

// CurationHold is one provider's share of a line: the protocols it serves the
// line on, the capabilities qualified on each of them, the token that a listed
// model ID must carry to belong to it, and the channel names that the file
// shows. Match defaults to the family's ID, and a channel that Match does not
// name is shown in upper case.
type CurationHold struct {
	Provider     string              `toml:"provider"`
	Protocols    []string            `toml:"protocols"`
	Capabilities map[string][]string `toml:"capabilities,omitempty"`
	Match        string              `toml:"match,omitempty"`
	Channels     map[string]string   `toml:"channels,omitempty"`
}

// CurationRecommendation is one client's declared choices, in preference order.
type CurationRecommendation struct {
	Primary      CurationChoice   `toml:"primary"`
	Alternatives []CurationChoice `toml:"alternatives"`
}

// CurationChoice names a model by the line it holds rather than by its ID: a
// provider, a family, an optional channel variant and an optional protocol.
type CurationChoice struct {
	Provider string `toml:"provider"`
	Family   string `toml:"family"`
	Channel  string `toml:"channel,omitempty"`
	Protocol string `toml:"protocol,omitempty"`
}

// ReadCuration reads and checks the curation declaration at path. An unknown
// field is refused by name, which is how a model ID in the declaration is
// refused.
func ReadCuration(path string) (Curation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Curation{}, err
	}
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var curation Curation
	if err := decoder.Decode(&curation); err != nil {
		return Curation{}, fmt.Errorf("%s: %w", path, err)
	}
	if _, err := curation.validate(); err != nil {
		return Curation{}, fmt.Errorf("%s: %w", path, err)
	}
	return curation, nil
}

func (c Curation) validate() (domain.Admission, error) {
	if c.Version != curationVersion {
		return domain.Admission{}, fmt.Errorf("the declaration has version %d, and this tool reads version %d", c.Version, curationVersion)
	}
	admitted, err := admission(c)
	if err != nil {
		return domain.Admission{}, err
	}
	if len(c.Providers) == 0 {
		return domain.Admission{}, errors.New("the declaration names no provider")
	}
	seen := map[string]bool{}
	for _, provider := range c.Providers {
		if provider.ID == "" {
			return domain.Admission{}, errors.New("a provider has no id")
		}
		if seen[provider.ID] {
			return domain.Admission{}, fmt.Errorf("provider %q is declared twice", provider.ID)
		}
		seen[provider.ID] = true
	}
	families := map[string]bool{}
	for _, family := range c.Families {
		if family.ID == "" {
			return domain.Admission{}, errors.New("a family has no id")
		}
		if families[family.ID] {
			return domain.Admission{}, fmt.Errorf("family %q is declared twice", family.ID)
		}
		families[family.ID] = true
		if err := validateWindow(family); err != nil {
			return domain.Admission{}, err
		}
		held := map[string]bool{}
		for _, hold := range family.Holds {
			if !seen[hold.Provider] {
				return domain.Admission{}, fmt.Errorf("family %q names provider %q, which the declaration does not define", family.ID, hold.Provider)
			}
			if held[hold.Provider] {
				return domain.Admission{}, fmt.Errorf("family %q holds provider %q twice", family.ID, hold.Provider)
			}
			held[hold.Provider] = true
			if len(hold.Protocols) == 0 {
				return domain.Admission{}, fmt.Errorf("family %q holds provider %q without a protocol", family.ID, hold.Provider)
			}
		}
	}
	for _, client := range slices.Sorted(maps.Keys(c.Recommendations)) {
		if err := c.undeclaredRecommendationClient(client); err != nil {
			return domain.Admission{}, err
		}
		recommendation := c.Recommendations[client]
		for _, choice := range recommendation.choices() {
			if !families[choice.Family] {
				return domain.Admission{}, fmt.Errorf("the %q recommendation names family %q, which the declaration does not define", client, choice.Family)
			}
			if !seen[choice.Provider] {
				return domain.Admission{}, fmt.Errorf("the %q recommendation names provider %q, which the declaration does not define", client, choice.Provider)
			}
		}
	}
	return admitted, nil
}

// undeclaredRecommendationClient refuses a recommendation whose client the
// declaration does not list, so that a misspelt client is named before the
// team file is written.
func (c Curation) undeclaredRecommendationClient(client string) error {
	for _, declared := range c.Clients {
		if declared.ID == client {
			return nil
		}
	}
	return fmt.Errorf("the %q recommendation names a client, which the declaration does not define", client)
}

// validateWindow checks one family's declared context window. A window is
// declared only when it differs from the domain default, and only together
// with the source that states it: a declared window narrows the default, so a
// value at or above the default says nothing and a window without a source
// cannot be checked. A source without a window names nothing it explains.
func validateWindow(family CurationFamily) error {
	if family.Window == 0 {
		if family.WindowSource != "" {
			return fmt.Errorf("family %q names window source %q without declaring a window", family.ID, family.WindowSource)
		}
		return nil
	}
	if family.WindowSource == "" {
		return fmt.Errorf("family %q declares window %d without naming its source", family.ID, family.Window)
	}
	if family.Window >= domain.DefaultContextWindow {
		return fmt.Errorf("family %q declares window %d, which is not below the default %d: a declared window narrows the default", family.ID, family.Window, domain.DefaultContextWindow)
	}
	if err := domain.ValidateContextWindow(family.Window); err != nil {
		return fmt.Errorf("family %q: %w", family.ID, err)
	}
	return nil
}

// choices returns the recommendation's choices in preference order.
func (r CurationRecommendation) choices() []CurationChoice {
	return append([]CurationChoice{r.Primary}, r.Alternatives...)
}
