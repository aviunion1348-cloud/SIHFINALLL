package main

// sign.go — ed25519 identity for the node.
//
// The per-node keypair is derived deterministically from a seed file so the
// same binary on the same node always signs with the same key (required for
// mesh impersonation checks). In the pilot the seed lives in the node's
// tamper-switch-protected NV slot; here it is data/seed.hex (32 bytes).
//
// A stolen node cannot impersonate the mesh: it cannot produce a valid seed,
// and its key can be revoked in the next signed OTA (see docs/threat-model.md).

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
)

type Identity struct {
	Seed    []byte
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
}

// NewIdentity derives a keypair from a seed (SHA-512 → ed25519 seed).
func NewIdentity(seed []byte) *Identity {
	digest := sha512.Sum512(seed)
	priv := ed25519.NewKeyFromSeed(digest[:32])
	return &Identity{Seed: seed, Public: priv.Public().(ed25519.PublicKey), Private: priv}
}

func (id *Identity) Sign(msg []byte) []byte {
	return ed25519.Sign(id.Private, msg)
}

// Verify checks an ed25519 signature.
func Verify(public ed25519.PublicKey, msg, sig []byte) bool {
	return ed25519.Verify(public, msg, sig)
}

// LoadIdentity reads path (hex, >=16 bytes) or generates one on first run and
// persists it 0600. Generation is logged so operators know a fresh key was
// created.
func LoadIdentity(path string) *Identity {
	if b, err := os.ReadFile(path); err == nil {
		seed, err := hex.DecodeString(string(b))
		if err == nil && len(seed) >= 16 {
			return NewIdentity(seed)
		}
		log.Printf("identity: seed at %s unreadable as hex; regenerating", path)
	}
	seed := make([]byte, 32)
	if _, err := rand.Read(seed); err != nil {
		log.Fatalf("identity: cannot generate seed: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		if err := os.WriteFile(path, []byte(hex.EncodeToString(seed)), 0o600); err != nil {
			log.Printf("identity: warning: could not persist seed: %v", err)
		} else {
			log.Printf("identity: generated fresh node seed at %s (chmod 600)", path)
		}
	}
	return NewIdentity(seed)
}
