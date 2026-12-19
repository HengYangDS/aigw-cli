package app

import (
	"fmt"
	"slices"
	"strings"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
)

// AuxiliaryReport is a client's auxiliary model as status, check and the
// selection previews name it: Model, as provider/model, while AIGW writes at
// least one of its slots, and Detail, why the client has none or which slots
// AIGW leaves.
type AuxiliaryReport struct {
	Model  string `json:"auxiliary_model,omitempty"`
	Detail string `json:"auxiliary_detail,omitempty"`
}

// ReportAuxiliary reports the auxiliary model of the admitted client, for its
// runtime and what its files hold (inspected), and names each slot that
// trails the selection until the next synchronization.
func ReportAuxiliary(admission domain.Admission, client string, runtime domain.Runtime, inspected adapter.AuxiliaryStatus) AuxiliaryReport {
	report := auxiliaryReport(admission, client, runtime, inspected)
	if len(inspected.Pending) > 0 {
		pending := "waiting for `aigw sync`: " + strings.Join(inspected.Pending, ", ")
		report.Detail = strings.Join(slices.DeleteFunc([]string{report.Detail, pending}, func(part string) bool { return part == "" }), "; ")
	}
	return report
}

// ReportInspectedAuxiliary reports the auxiliary model of a client whose
// files were inspected as status. A client that is disabled, or whose files
// do not match the selection, holds no slot that AIGW writes, so the report
// names no auxiliary model and says why.
func ReportInspectedAuxiliary(admission domain.Admission, client string, runtime domain.Runtime, status adapter.Status) AuxiliaryReport {
	report := ReportAuxiliary(admission, client, runtime, status.Auxiliary)
	if status.Ready || report.Model == "" {
		return report
	}
	reason := status.Issue
	if reason == "" {
		reason = "the client's files do not match the selection"
	}
	return AuxiliaryReport{Detail: "AIGW writes no slot of " + report.Model + ": " + reason}
}

// auxiliaryReport is the report of the client's auxiliary model before its
// pending slots are named.
func auxiliaryReport(admission domain.Admission, client string, runtime domain.Runtime, inspected adapter.AuxiliaryStatus) AuxiliaryReport {
	auxiliary := runtime.Auxiliary
	switch spec, _ := admission.Spec(client); {
	case !spec.AuxiliaryModel:
		return AuxiliaryReport{Detail: admission.ProductName(client) + " takes no auxiliary model from AIGW"}
	case runtime.FamilyID == "":
		return AuxiliaryReport{Detail: "no selected model resolves, so it has no auxiliary model"}
	case auxiliary.Family == "":
		return AuxiliaryReport{Detail: fmt.Sprintf("family %s declares no auxiliary family", runtime.FamilyID)}
	case !auxiliary.Present():
		return AuxiliaryReport{Detail: fmt.Sprintf("provider %s lists no model of the auxiliary family %s on %s", runtime.ProviderID, auxiliary.Family, runtime.Protocol)}
	}
	var left []string
	if len(inspected.UserSlots) > 0 {
		left = append(left, "the user's own value stays in "+strings.Join(inspected.UserSlots, ", "))
	}
	for _, withheld := range inspected.Withheld {
		left = append(left, fmt.Sprintf("%s will not use the selected auxiliary model because its window of %d tokens is below the slot's threshold of %d tokens", withheld.Slot, withheld.Window, withheld.Threshold))
	}
	report := AuxiliaryReport{Model: auxiliary.Model.String(), Detail: strings.Join(left, "; ")}
	switch {
	case len(inspected.Written) == 0 && len(left) > 0:
		report.Model, report.Detail = "", "AIGW writes no slot of "+auxiliary.Model.String()+": "+report.Detail
	case auxiliary.ID != auxiliary.Family:
		// The provider lists only channels of the family, so name the one that
		// serves it and why the family's own model does not.
		note := fmt.Sprintf("provider %s lists no model %s on %s, so the family's first listed model %s serves it", runtime.ProviderID, auxiliary.Family, runtime.Protocol, auxiliary.ID)
		report.Detail = strings.Join(slices.DeleteFunc([]string{report.Detail, note}, func(part string) bool { return part == "" }), "; ")
	}
	return report
}
