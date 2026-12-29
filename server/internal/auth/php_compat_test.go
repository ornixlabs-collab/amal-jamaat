package auth

import (
	"crypto/ed25519"
	"encoding/hex"
	"testing"
)

// A key, nonce and signature made with PHP's sodium_crypto_sign_detached,
// the same call the phone app uses. Go must accept it.
func TestAcceptsASignatureMadeByThePhoneAppsLibsodium(t *testing.T) {
	pub, _ := hex.DecodeString("ca6501998acb1eed64fa82697aab77fd37aa9f3112812840d5e2527f116f38e4")
	nonce, _ := hex.DecodeString("25d08cfae2962b8bd784841518d3977f086eeeacf880d398689d74bb05c796a3")
	sig, _ := hex.DecodeString("5318e0ae555ac942f23aec996f1c9250de459f49050c95186a27b48d8cc0a2a4f96342d56a8d8d7c195d7d15b76a61faaceac0efa78b1fb7490b8405e6cfd608")

	if !ed25519.Verify(pub, SignedMessage(nonce), sig) {
		t.Fatal("Go rejected a signature made by libsodium in PHP")
	}
}
