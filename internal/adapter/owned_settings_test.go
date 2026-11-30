package adapter

import (
	"bytes"
	"testing"

	"aigw-cli/internal/platform"
)

// A record that the previous release wrote, with an entry that this release
// does not know, is read and written back byte for byte, and a transition that
// changes no entry leaves it alone.
func TestARecordOfOwnedSettingsIsWrittenBackAsItWasRead(t *testing.T) {
	written := []byte(`{
  "version": 1,
  "writer_id": "aigw-cli",
  "keys": {
    "modelContextLimits": {
      "original": {
        "present": false
      },
      "written_sha256": "feed",
      "later_field": true
    },
    "modelOverrides": {
      "original": {
        "present": true,
        "value": {
          "claude-opus-5-5": "users-opus"
        }
      },
      "written_sha256": "beef"
    }
  }
}
`)
	before := platform.FileSnapshot{Exists: true, Data: written}
	record, err := ReadOwnedSettings("settings.json", before)
	if err != nil {
		t.Fatal(err)
	}
	if got := EncodeOwnedSettings(record.Keys); !bytes.Equal(got, written) {
		t.Fatalf("the record was written back as\n%s\nwant\n%s", got, written)
	}
	if got := PlanOwnedSettings(before, record.Keys); got != SettingsRecordUnchanged {
		t.Fatalf("a record with no changed entry is planned as %v, want unchanged", got)
	}
}
