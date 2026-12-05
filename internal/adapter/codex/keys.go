package codex

import (
	"reflect"
	"strings"

	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
)

// ownedKeys are the configuration keys that AIGW writes for Codex, as dotted
// names in the form in which Codex prints one: a root selection as `model`, a
// scheduler key as `features.multi_agent_v2.max_concurrent_threads_per_session`,
// and a provider field of AIGW's own provider table as
// `model_providers.aigw.base_url`. The table is named, never wildcarded:
// Codex may hold other provider tables that AIGW neither writes nor repairs.
//
// The declaration is computed from the structures that write the configuration:
// `projectCodex`'s root selections, `codexSchedulerKeys` with the keys it
// retires, and the toml fields of `codexProviderProjection`, whose nested
// `auth` table contributes its own fields. A field that the projection struct
// begins to write joins the declaration without a second list.
func ownedKeys() clientverification.OwnedKeys {
	keys := clientverification.OwnedKeys{"model", "model_provider", "model_catalog_json"}
	for table, fields := range codexSchedulerKeys {
		for field := range fields {
			keys = append(keys, table+"."+field)
		}
	}
	for table, retired := range codexRetiredSchedulerKeys {
		for _, field := range retired {
			keys = append(keys, table+"."+field)
		}
	}
	for _, field := range tomlPaths(reflect.TypeFor[codexProviderProjection](), "") {
		keys = append(keys, "model_providers."+modelProviderAIGW+"."+field)
	}
	return keys
}

// tomlPaths returns the dotted paths of the toml fields of one struct type
// under prefix, descending into a nested struct's own fields.
func tomlPaths(kind reflect.Type, prefix string) []string {
	var paths []string
	for field := range kind.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("toml"), ",")
		if name == "" || name == "-" {
			continue
		}
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		inner := field.Type
		if inner.Kind() == reflect.Pointer {
			inner = inner.Elem()
		}
		if inner.Kind() == reflect.Struct {
			paths = append(paths, tomlPaths(inner, path)...)
			continue
		}
		paths = append(paths, path)
	}
	return paths
}

// declaration is what this adapter says it wrote for Codex, which decides
// whether a diagnostic Codex prints is AIGW's to repair.
func declaration(selected domain.Runtime) clientverification.Declaration {
	return clientverification.Declaration{Label: "Codex", Keys: ownedKeys(), Model: selected.UpstreamModel}
}
