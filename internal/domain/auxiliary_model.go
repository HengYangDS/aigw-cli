package domain

// AuxiliaryModel is a selection's auxiliary model. Family is the auxiliary
// family that the selected family declares, empty when it declares none.
// Model is that family's model among the selection's FamilyModels, and ID and
// Window are its provider's model ID and its window in tokens; Model is zero
// when the provider does not serve the family on the selected protocol.
type AuxiliaryModel struct {
	Family string
	Model  ModelRef
	ID     string
	Window int
}

// Present reports whether the selection has an auxiliary model.
func (auxiliary AuxiliaryModel) Present() bool { return !auxiliary.Model.IsZero() }

// auxiliaryModel is the model of selected's auxiliary family on its provider
// and protocol: the one whose model ID equals the family ID, so that the
// family's own model wins over a channel of it however the two are declared;
// where the provider lists only channels, the first in configuration order.
// Without a declared auxiliary family, or without a model of it there, Model
// stays zero.
func (c *Config) auxiliaryModel(selected ModelRef, protocol EndpointProtocol) AuxiliaryModel {
	auxiliary := AuxiliaryModel{Family: c.Families[c.Models[selected].FamilyID()].Auxiliary}
	if auxiliary.Family == "" {
		return auxiliary
	}
	provider := c.Models[selected].Provider
	if protocol == "" || c.Providers[provider].Endpoints.For(protocol) == "" {
		return auxiliary
	}
	for _, ref := range c.ProviderModelRefs(provider) {
		model := c.Models[ref]
		if model.FamilyID() != auxiliary.Family || !modelAdmitsProtocol(model, protocol) {
			continue
		}
		if auxiliary.Model.IsZero() {
			auxiliary.Model, auxiliary.ID, auxiliary.Window = ref, model.ID, model.Window()
		}
		if model.ID == auxiliary.Family {
			auxiliary.Model, auxiliary.ID, auxiliary.Window = ref, model.ID, model.Window()
			break
		}
	}
	return auxiliary
}
