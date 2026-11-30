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

// auxiliaryModel is the model of selected's auxiliary family among its
// FamilyModels on protocol, which is the family's first model there in
// configuration order. Without a declared auxiliary family, or without a
// model of it there, Model stays zero.
func (c *Config) auxiliaryModel(selected ModelRef, protocol EndpointProtocol) AuxiliaryModel {
	auxiliary := AuxiliaryModel{Family: c.Families[c.Models[selected].FamilyID()].Auxiliary}
	if auxiliary.Family == "" {
		return auxiliary
	}
	for _, ref := range c.FamilyModels(selected, protocol) {
		if model := c.Models[ref]; model.FamilyID() == auxiliary.Family {
			auxiliary.Model, auxiliary.ID, auxiliary.Window = ref, model.ID, model.Window()
			break
		}
	}
	return auxiliary
}
