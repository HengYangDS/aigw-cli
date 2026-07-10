package account_test

import (
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/account"
)

func TestMemoryStoreKeepsAccountProbeCredentialSeparate(t *testing.T) {
	store := account.NewMemoryStore()
	want := account.Credential{SystemToken: "system-secret", UserID: "10000"}
	if err := store.Set("dmx", want); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get("dmx")
	if err != nil || got != want {
		t.Fatalf("Get = %#v, %v", got, err)
	}
	if err := store.Delete("dmx"); err != nil || store.Has("dmx") {
		t.Fatalf("delete = %v, has=%v", err, store.Has("dmx"))
	}
}
