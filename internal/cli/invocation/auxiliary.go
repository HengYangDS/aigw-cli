package invocation

// AuxiliaryLine is the line that text output gives a client's auxiliary
// model: the model with any slot that AIGW leaves, or why it has none.
func AuxiliaryLine(model, detail string) string {
	switch {
	case model == "" && detail == "":
		return "None"
	case model == "":
		return "None · " + detail
	case detail == "":
		return model
	}
	return model + " · " + detail
}
