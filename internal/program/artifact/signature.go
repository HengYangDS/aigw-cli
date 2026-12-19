package artifact

import (
	"bytes"
	_ "crypto/sha256" // Register both hash algorithms supported by SSHSIG.
	_ "crypto/sha512"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/hiddeco/sshsig"
	"golang.org/x/crypto/ssh"
)

// SignatureNamespace separates release signatures from Git and authentication.
const SignatureNamespace = "aigw-release"

// BuildReleasePublicKey is bound by the release producer, never a download peer.
var BuildReleasePublicKey string

// CanonicalPublicKey admits one option-free key and removes its comment.
func CanonicalPublicKey(publicKey string) (string, error) {
	key, err := parseReleasePublicKey(publicKey)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))), nil
}

func parseReleasePublicKey(publicKey string) (ssh.PublicKey, error) {
	lines := strings.Split(strings.ReplaceAll(publicKey, "\r\n", "\n"), "\n")
	keys := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		keys = append(keys, trimmed)
	}
	if len(keys) != 1 {
		return nil, errors.New("release signer must contain exactly one SSH public key without options")
	}
	key, _, options, rest, err := ssh.ParseAuthorizedKey([]byte(keys[0]))
	if err != nil {
		return nil, fmt.Errorf("release signer must be a valid SSH public key: %w", err)
	}
	if len(options) != 0 || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("release signer must contain exactly one SSH public key without options")
	}
	return key, nil
}

// VerifySignature authenticates a checksum manifest against independent trust.
func VerifySignature(manifestPath, signaturePath, publicKey string) error {
	key, err := parseReleasePublicKey(publicKey)
	if err != nil {
		return err
	}
	manifest, signature, err := readSignedManifest(manifestPath, signaturePath)
	if err != nil {
		return err
	}
	return verifyManifest(manifest, signature, key)
}

// verifyEnvelope checks a manifest's detached signature, as ssh-keygen writes it,
// against the key that the signature names. It proves the signature's form,
// namespace and integrity, not that its signer is authorized.
func verifyEnvelope(manifestPath, signaturePath string) error {
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read signed release manifest: %w", err)
	}
	armored, err := os.ReadFile(signaturePath)
	if err != nil {
		return fmt.Errorf("read release signature: %w", err)
	}
	signature, err := unarmorExact(armored)
	if err != nil {
		return err
	}
	return verifyManifest(manifest, signature, signature.PublicKey)
}

// unarmorExact decodes one bare signature block, with no text or headers around
// it and no bytes after the signature that it holds.
func unarmorExact(armored []byte) (*sshsig.Signature, error) {
	begin := []byte("-----BEGIN " + sshsig.PEMType + "-----")
	if !bytes.HasPrefix(armored, begin) {
		return nil, errors.New("decode release signature: not one bare SSH signature block")
	}
	_, afterFirst, found := bytes.Cut(armored, []byte("\n"))
	if !found {
		return nil, errors.New("decode release signature: not one bare SSH signature block")
	}
	if bytes.Contains(afterFirst, []byte("-----BEGIN ")) {
		return nil, errors.New("decode release signature: not one bare SSH signature block")
	}
	block, rest := pem.Decode(armored)
	if block == nil || block.Type != sshsig.PEMType || len(block.Headers) != 0 || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("decode release signature: not one bare SSH signature block")
	}
	signature, err := sshsig.ParseSignature(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("decode release signature: %w", err)
	}
	if !bytes.Equal(signature.Marshal(), block.Bytes) {
		return nil, errors.New("decode release signature: bytes follow the signature")
	}
	return signature, nil
}

func readSignedManifest(manifestPath, signaturePath string) ([]byte, *sshsig.Signature, error) {
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read signed release manifest: %w", err)
	}
	armored, err := os.ReadFile(signaturePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read release signature: %w", err)
	}
	signature, err := unarmorExact(armored)
	if err != nil {
		return nil, nil, err
	}
	return manifest, signature, nil
}

func verifyManifest(manifest []byte, signature *sshsig.Signature, key ssh.PublicKey) error {
	if err := sshsig.Verify(bytes.NewReader(manifest), signature, key, signature.HashAlgorithm, SignatureNamespace); err != nil {
		return fmt.Errorf("authenticate release manifest: %w", err)
	}
	return nil
}
