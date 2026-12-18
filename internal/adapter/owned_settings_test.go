package adapter

import (
	"bytes"
	"encoding/json"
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

// Under YieldToUser a slot that AIGW never recorded is the user's even when it
// already names the route that AIGW would write.
func TestAnUnrecordedSettingThatEqualsTheDesiredValueStaysTheUsers(t *testing.T) {
	current := RawJSON(map[string]string{"provider": "aigw-gateway-anthropic", "model": "fast-model"})
	if action, err := DecideOwnedSetting(current, current, nil, YieldToUser); err != nil || action != SettingLeave {
		t.Fatalf("an unrecorded slot equal to the desired route = %v, %v; want leave", action, err)
	}
	if action, err := DecideOwnedSetting(nil, current, nil, YieldToUser); err != nil || action != SettingWrite {
		t.Fatalf("an absent slot with a desired route = %v, %v; want write", action, err)
	}
}

// Under YieldToUser a value that replaced AIGW's own and equals the desired
// one stays the user's: the entry is forgotten, so a later withdrawal leaves
// the user's choice than restoring what was there before AIGW wrote.
func TestAUserValueThatMatchesTheDesiredOneIsStillForgotten(t *testing.T) {
	before := RawJSON(map[string]string{"provider": "aigw-gateway-anthropic", "model": "fast-model"})
	user := RawJSON(map[string]string{"provider": "custom", "model": "user-model"})
	entry, err := json.Marshal(OwnedSetting{Original: CaptureOptional(before), WrittenSHA256: ValueDigest(before)})
	if err != nil {
		t.Fatal(err)
	}
	action, err := DecideOwnedSetting(user, user, entry, YieldToUser)
	if err != nil || action != SettingForget {
		t.Fatalf("a user value equal to the desired route = %v, %v; want forget", action, err)
	}
	if action, err := DecideOwnedSetting(user, user, entry, ReplaceForeign); err != nil || action != SettingWrite {
		t.Fatalf("under ReplaceForeign the desired route = %v, %v; want write", action, err)
	}
}
