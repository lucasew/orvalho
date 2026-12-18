package identity

import (
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	"filippo.io/age"
	"github.com/btcsuite/btcd/address/v2/bech32"
	"github.com/stellar/go/exp/crypto/derivation"
	"github.com/tyler-smith/go-bip39"
	"golang.org/x/crypto/ssh"
)

var (
	ErrBadSSHKeyLength = errors.New("derived SSH key length is not 32")
	ErrBadAgeKeyLength = errors.New("derived Age key length is not 32")
)

// Constants defined in requirements
const (
	CoinType    = 59356 // 59356'
	SSHPathBase = "m/44'/59356'/0'/0'"
	AgePathBase = "m/44'/59356'/1'/0'"
)

// Identity holds the derived keys and identity information.
type Identity struct {
	SSHPrivateKeyPEM string
	SSHPublicKey     string
	AgeIdentity      *age.X25519Identity
	AgeRecipient     string
}

// DeriveIdentities derives SSH and Age keys from a BIP-39 mnemonic.
func DeriveIdentities(mnemonic, passphrase string) (*Identity, error) {
	// 1. Generate Seed from Mnemonic
	seed := bip39.NewSeed(mnemonic, passphrase)

	// 2. Derive SSH Key
	// Path: m / 44' / 59356' / 0' / 0'
	sshKey, err := derivation.DeriveForPath(SSHPathBase, seed)
	if err != nil {
		return nil, fmt.Errorf("derive SSH key: %w", err)
	}

	// The derived key is the seed for Ed25519
	if len(sshKey.Key) != 32 {
		return nil, fmt.Errorf("%w: %d", ErrBadSSHKeyLength, len(sshKey.Key))
	}
	sshPrivKey := ed25519.NewKeyFromSeed(sshKey.Key)
	sshPubKey := sshPrivKey.Public().(ed25519.PublicKey)

	// Convert to SSH Public Key format
	sshPub, err := ssh.NewPublicKey(sshPubKey)
	if err != nil {
		return nil, fmt.Errorf("create SSH public key: %w", err)
	}
	sshAuthorizedKey := string(ssh.MarshalAuthorizedKey(sshPub))

	// Convert to PEM format (OpenSSH)
	pemBlock, err := ssh.MarshalPrivateKey(sshPrivKey, "")
	if err != nil {
		return nil, fmt.Errorf("marshal SSH private key: %w", err)
	}
	sshPemBytes := pem.EncodeToMemory(pemBlock)

	// 3. Derive Age Key
	// Path: m / 44' / 59356' / 1' / 0'
	ageKey, err := derivation.DeriveForPath(AgePathBase, seed)
	if err != nil {
		return nil, fmt.Errorf("derive Age key: %w", err)
	}

	if len(ageKey.Key) != 32 {
		return nil, fmt.Errorf("%w: %d", ErrBadAgeKeyLength, len(ageKey.Key))
	}

	// Encode to Bech32 with HRP "AGE-SECRET-KEY-" to use age.ParseX25519Identity
	// Note: age uses "age-secret-key-" as HRP, and capitalizes it in output usually, but bech32 library might handle it.
	// age docs say "AGE-SECRET-KEY-1..." but bech32 is case-insensitive (usually upper in QR, lower in text, but age uses upper for secret keys).
	// Let's use lower case HRP "age-secret-key-" and convert to upper if needed, or let Parse handle it.
	// age.ParseX25519Identity expects the string representation.

	// Convert bytes to 5-bit groups
	converted, err := bech32.ConvertBits(ageKey.Key, 8, 5, true)
	if err != nil {
		return nil, fmt.Errorf("convert bits for bech32: %w", err)
	}

	encoded, err := bech32.Encode("age-secret-key-", converted)
	if err != nil {
		return nil, fmt.Errorf("encode bech32: %w", err)
	}

	// age expects uppercase HRP for secret keys?
	// The example shows "AGE-SECRET-KEY-1...".
	// bech32.Encode returns lowercase usually.
	// Let's Convert to upper case just in case, or let Parse handle it.
	// ParseX25519Identity implementation likely handles it.
	// However, standard Age secret keys are uppercase.
	encoded = strings.ToUpper(encoded)

	ageIdentity, err := age.ParseX25519Identity(encoded)
	if err != nil {
		return nil, fmt.Errorf("parse generated Age identity: %w", err)
	}

	return &Identity{
		SSHPrivateKeyPEM: string(sshPemBytes),
		SSHPublicKey:     strings.TrimSpace(sshAuthorizedKey),
		AgeIdentity:      ageIdentity,
		AgeRecipient:     ageIdentity.Recipient().String(),
	}, nil
}
