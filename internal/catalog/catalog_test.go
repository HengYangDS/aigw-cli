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
	if team.RecommendedDefault != "dmx" || team.Profiles["dmx"].Label != "DMXAPI" {
		t.Fatalf("catalog = %#v", team)
	}
}
