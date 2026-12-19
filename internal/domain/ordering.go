package domain

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// displayOrder is the order of a configuration's providers, families and
// models that its file gives: the file's arrays are its display order, so
// every list follows the file. The store records it as it reads the file
// through the Append methods. An entry that a command adds to a map directly
// comes after the recorded ones, in identity order, so that no list depends
// on map order. No recorded list names an identity twice: each writer records
// a list that these methods returned, that list with one identity that it does
// not hold, or (a team file's merge) one such list followed by the entries of
// another that it does not hold.
type displayOrder struct {
	providers []string
	families  []string
	models    []ModelRef
}

func (order displayOrder) clone() displayOrder {
	return displayOrder{providers: slices.Clone(order.providers), families: slices.Clone(order.families), models: slices.Clone(order.models)}
}

// ProviderIDs returns the providers in display order.
func (c *Config) ProviderIDs() []string {
	return inDisplayOrder(c.order.providers, c.Providers, strings.Compare)
}

// FamilyIDs returns the families in display order.
func (c *Config) FamilyIDs() []string {
	return inDisplayOrder(c.order.families, c.Families, strings.Compare)
}

// ModelRefs returns every model in display order: grouped by provider in the
// providers' order, and within one provider in the order of its models.
func (c *Config) ModelRefs() []ModelRef {
	refs := inDisplayOrder(c.order.models, c.Models, compareModelRefs)
	rank := make(map[string]int, len(c.Providers))
	for index, id := range c.ProviderIDs() {
		rank[id] = index
	}
	byProvider := func(left, right ModelRef) int {
		leftRank, leftKnown := rank[left.provider]
		rightRank, rightKnown := rank[right.provider]
		switch {
		case leftKnown && rightKnown:
			return cmp.Compare(leftRank, rightRank)
		case leftKnown != rightKnown:
			// A model of an unknown provider, which validation refuses,
			// comes last.
			if leftKnown {
				return -1
			}
			return 1
		default:
			return strings.Compare(left.provider, right.provider)
		}
	}
	// A recorded order that an Append wrote is grouped by provider already; it
	// is sorted only when an entry that a command set directly breaks that.
	if !slices.IsSortedFunc(refs, byProvider) {
		slices.SortStableFunc(refs, byProvider)
	}
	return refs
}

// ProviderModelRefs returns the models of one provider in display order.
func (c *Config) ProviderModelRefs(id string) []ModelRef {
	return slices.DeleteFunc(c.ModelRefs(), func(ref ModelRef) bool { return ref.provider != id })
}

// AppendProvider adds a provider that the configuration does not have yet,
// last in display order. An ID that it has already is refused, as a file
// that names one provider twice.
func (c *Config) AppendProvider(id string, provider Provider) error {
	if _, exists := c.Providers[id]; exists {
		return fmt.Errorf("provider %q is defined twice", id)
	}
	for existing := range c.Providers {
		if SameIdentifier(existing, id) {
			return errCaseCollision(id, existing)
		}
	}
	c.order.providers = append(c.ProviderIDs(), id)
	if c.Providers == nil {
		c.Providers = map[string]Provider{}
	}
	// The map key owns the identity; every Provider in the map carries it, so
	// a value read out of the map names itself.
	provider.ID = id
	c.Providers[id] = provider
	return nil
}

// AppendFamily adds a family that the configuration does not have yet, last
// in display order. An ID that it has already is refused.
func (c *Config) AppendFamily(id string, family Family) error {
	if _, exists := c.Families[id]; exists {
		return fmt.Errorf("family %q is defined twice", id)
	}
	c.order.families = append(c.FamilyIDs(), id)
	if c.Families == nil {
		c.Families = map[string]Family{}
	}
	c.Families[id] = family
	return nil
}

// AppendModel adds a model that the configuration does not have yet, last
// among its provider's models in display order, under its reference. A
// provider's model ID that it has already is refused.
func (c *Config) AppendModel(model Model) error {
	if _, err := c.AppendModels([]Model{model}); err != nil {
		return err
	}
	return nil
}

// AppendModels adds models that the configuration does not have yet, in the
// given order, as AppendModel adds one. A configuration being built from its
// file records its order once here instead of copying and reconciling the
// whole order for every model. It refuses a model that the configuration or
// an earlier model of the batch already has, applies nothing in that case and
// returns that model's reference.
func (c *Config) AppendModels(models []Model) (ModelRef, error) {
	if len(models) == 0 {
		return ModelRef{}, nil
	}
	pending := make(map[ModelRef]bool, len(models))
	for _, model := range models {
		ref := model.Ref()
		if _, exists := c.Models[ref]; exists || pending[ref] {
			return ref, fmt.Errorf("provider %q defines model %q twice", model.Provider, model.ID)
		}
		pending[ref] = true
	}
	order := c.order.models
	if len(order) != len(c.Models) || slices.ContainsFunc(order, func(ref ModelRef) bool {
		_, exists := c.Models[ref]
		return !exists
	}) {
		order = c.ModelRefs()
	}
	if c.Models == nil {
		c.Models = map[ModelRef]Model{}
	}
	for _, model := range models {
		ref := model.Ref()
		order = append(order, ref)
		c.Models[ref] = model
	}
	c.order.models = order
	return ModelRef{}, nil
}

// normalizeOrder records the display order of every entry, so that two
// configurations with the same entries in the same order are equal.
func (c *Config) normalizeOrder() {
	c.order = displayOrder{
		providers: slices.Clip(nilWhenEmpty(c.ProviderIDs())),
		families:  slices.Clip(nilWhenEmpty(c.FamilyIDs())),
		models:    slices.Clip(nilWhenEmpty(c.ModelRefs())),
	}
}

func nilWhenEmpty[T any](values []T) []T {
	if len(values) == 0 {
		return nil
	}
	return values
}

// inDisplayOrder returns the keys of entries: those that recorded names, in
// its order, then the others sorted by compare.
func inDisplayOrder[K comparable, V any](recorded []K, entries map[K]V, compare func(K, K) int) []K {
	ordered := make([]K, 0, len(entries))
	// A recorded order as long as the entries that names none that is gone
	// names each of them once, since no recorded list repeats an identity: it
	// is the order, as it is after every read of a file and append.
	if len(recorded) == len(entries) && !slices.ContainsFunc(recorded, func(key K) bool {
		_, exists := entries[key]
		return !exists
	}) {
		return append(ordered, recorded...)
	}
	listed := make(map[K]bool, len(entries))
	for _, key := range recorded {
		if _, exists := entries[key]; exists && !listed[key] {
			ordered = append(ordered, key)
			listed[key] = true
		}
	}
	// Only the entries that no order recorded are sorted: a configuration read
	// from its file records every entry, and an Append reads the whole order.
	var rest []K
	for key := range entries {
		if !listed[key] {
			rest = append(rest, key)
		}
	}
	slices.SortFunc(rest, compare)
	return append(ordered, rest...)
}

func compareModelRefs(left, right ModelRef) int {
	return cmp.Or(strings.Compare(left.provider, right.provider), strings.Compare(left.id, right.id))
}

// CompareProtocols orders protocols as output names them: anthropic,
// responses, then chat.
func CompareProtocols(left, right EndpointProtocol) int {
	return cmp.Compare(slices.Index(knownProtocols, left), slices.Index(knownProtocols, right))
}
