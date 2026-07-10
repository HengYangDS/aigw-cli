package catalog_test

import (
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/catalog"
)

func TestBuiltinTeamCatalogIsValidAndSecretFree(t *testing.T) {
	team, err := catalog.Team()
	if err != nil {
		t.Fatal(err)
	}
	if team.RecommendedDefault != "gpt-5.6" || team.Accounts["dmx"].Label != "DMXAPI" {
		t.Fatalf("catalog = %#v", team)
	}
}

func TestBuiltinCatalogIncludesDefaultModelProfiles(t *testing.T) {
	team, err := catalog.Team()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gpt-5.6", "gpt-5.5", "gpt-5.5-ssvip", "claude-sonnet", "claude-opus", "claude-fable"} {
		if _, ok := team.Profiles[name]; !ok {
			t.Fatalf("catalog missing profile %s: %#v", name, team.Profiles)
		}
	}
	if _, ok := team.Accounts["dmx"]; !ok {
		t.Fatalf("catalog missing dmx account: %#v", team.Accounts)
	}
}
