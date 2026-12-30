// Package phrase makes the 12-word recovery phrase and its account key the
// same way the phone does: BIP-39 English words, the seed from PBKDF2 with
// no passphrase, and the Ed25519 key from its first 32 bytes.
package phrase

import (
	"crypto/ed25519"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	_ "embed"
	"strings"
)

//go:embed english.txt
var english string

var wordlist = strings.Fields(english)

// New makes a fresh phrase and its public key.
func New() ([]string, ed25519.PublicKey, error) {
	entropy := make([]byte, 16)
	if _, err := rand.Read(entropy); err != nil {
		return nil, nil, err
	}
	words := FromEntropy(entropy)
	pub, err := PublicKey(words)
	return words, pub, err
}

// FromEntropy turns 16 bytes into 12 words, with the BIP-39 checksum.
func FromEntropy(entropy []byte) []string {
	sum := sha256.Sum256(entropy)
	bits := append(append([]byte{}, entropy...), sum[0])
	words := make([]string, 0, 12)
	for i := 0; i < 12; i++ {
		index := 0
		for b := i * 11; b < i*11+11; b++ {
			index = index<<1 | int(bits[b/8]>>(7-uint(b%8))&1)
		}
		words = append(words, wordlist[index])
	}
	return words
}

// PublicKey is the account key the phone derives from the words.
func PublicKey(words []string) (ed25519.PublicKey, error) {
	seed, err := seedWith(words, "")
	if err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(seed[:32]).Public().(ed25519.PublicKey), nil
}

// Seed is the 64-byte BIP-39 seed of the words, with no passphrase.
func Seed(words []string) ([]byte, error) {
	return seedWith(words, "")
}

func seedWith(words []string, passphrase string) ([]byte, error) {
	return pbkdf2.Key(sha512.New, strings.Join(words, " "), []byte("mnemonic"+passphrase), 2048, 64)
}
