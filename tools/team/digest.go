package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// qualifyPath is the default path for the qualification record, relative to the
// repository root. It is local and untracked: build/ is in .gitignore.
const qualifyPath = "build/runtime/work/team-qualify.toml"

// ModelDefinition is the canonical set of fields that identify one model's
// projected form. A change to any field yields a different digest.
type ModelDefinition struct {
	Provider  string
	ID        string
	Family    string
	Protocols []string // sorted; each is the protocol's Name()
	Window    int
}

// Digest returns a stable hex string that identifies this definition. Equal
// definitions produce equal digests; a changed window, protocol set, or any
// other field produces a different one.
func (d ModelDefinition) Digest() string {
	sorted := make([]string, len(d.Protocols))
	copy(sorted, d.Protocols)
	sort.Strings(sorted)
	payload := fmt.Sprintf("%s\n%s\n%s\n%s\n%d",
		d.Provider,
		d.ID,
		d.Family,
		strings.Join(sorted, ","),
		d.Window,
	)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
