package cryptoservice

import (
	"strings"
	"testing"
)

func TestSignAndVerify(t *testing.T) {
	config := Config{
		Algorithm: AlgorithmMLDSA44,
		Context:   "test-v1",
	}

	signer, err := NewSigner(config)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewVerifier(
		config,
		signer.PublicKey(),
	)
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("crypto agility test")

	signature, err := signer.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if err := verifier.Verify(message, signature); err != nil {
		t.Fatalf("verify failed: %v", err)
	}
}

func TestTamperedMessage(t *testing.T) {
	config := Config{
		Algorithm: AlgorithmMLDSA44,
		Context:   "test-v1",
	}

	signer, err := NewSigner(config)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewVerifier(
		config,
		signer.PublicKey(),
	)
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("original message")

	signature, err := signer.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	err = verifier.Verify(
		[]byte("modified message"),
		signature,
	)
	if err == nil {
		t.Fatal("tampered message should not verify")
	}
}

func TestContextMismatch(t *testing.T) {
	signerConfig := Config{
		Algorithm: AlgorithmMLDSA44,
		Context:   "release-v1",
	}

	verifierConfig := Config{
		Algorithm: AlgorithmMLDSA44,
		Context:   "payment-v1",
	}

	signer, err := NewSigner(signerConfig)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewVerifier(
		verifierConfig,
		signer.PublicKey(),
	)
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("context test")

	signature, err := signer.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if err := verifier.Verify(message, signature); err == nil {
		t.Fatal("signature should not verify with a different context")
	}
}

func TestUnsupportedAlgorithm(t *testing.T) {
	_, err := NewSigner(Config{
		Algorithm: "UNKNOWN",
	})

	if err == nil {
		t.Fatal("unsupported algorithm should be rejected")
	}

	if !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInvalidContext(t *testing.T) {
	config := Config{
		Algorithm: AlgorithmMLDSA44,
		Context:   strings.Repeat("a", 256),
	}

	if err := ValidateConfig(config); err == nil {
		t.Fatal("context longer than 255 bytes should be rejected")
	}
}
