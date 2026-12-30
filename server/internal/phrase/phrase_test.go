package phrase

import (
	"encoding/hex"
	"strings"
	"testing"
)

// The official BIP-39 test vector for all-zero entropy, passphrase "TREZOR".
func TestOfficialVector(t *testing.T) {
	words := FromEntropy(make([]byte, 16))
	if strings.Join(words, " ") != "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about" {
		t.Fatalf("words = %v", words)
	}
	seed, err := seedWith(words, "TREZOR")
	if err != nil {
		t.Fatal(err)
	}
	want := "c55257c360c07c72029aebc1b53c05ed0362ada38ead3e3e9efa3708e53495531f09a6987599d18264c1e1c92f2cf141630c7a3c4ab7c81b2f001698e7463b04"
	if hex.EncodeToString(seed) != want {
		t.Errorf("seed = %x", seed)
	}
}

func TestNewGivesTwelveWordsAndADeterministicKey(t *testing.T) {
	words, pub, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if len(words) != 12 || len(pub) != 32 {
		t.Fatalf("got %d words, %d byte key", len(words), len(pub))
	}
	again, err := PublicKey(words)
	if err != nil || string(again) != string(pub) {
		t.Error("the same words must give the same key")
	}
}
