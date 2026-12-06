package signature

import (
	"bytes"
	"crypto/mldsa"
	"testing"
)

func TestSignAndVerify(t *testing.T) {
	params := mldsa.MLDSA44()

	privateKey, err := GenerateKey(params)
	if err != nil {
		t.Fatal(err)
	}

	publicKey := privateKey.PublicKey()

	message := []byte("hello, post-quantum world")

	sig, err := Sign(
		privateKey,
		message,
		DefaultContext,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(sig) != params.SignatureSize() {
		t.Fatalf(
			"unexpected signature size: got %d, want %d",
			len(sig),
			params.SignatureSize(),
		)
	}

	if err := Verify(
		publicKey,
		message,
		sig,
		DefaultContext,
	); err != nil {
		t.Fatalf("verify failed: %v", err)
	}
}

func TestTamperedMessage(t *testing.T) {
	privateKey, err := GenerateKey(mldsa.MLDSA44())
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("original message")

	sig, err := Sign(
		privateKey,
		message,
		DefaultContext,
	)
	if err != nil {
		t.Fatal(err)
	}

	tampered := []byte("modified message")

	err = Verify(
		privateKey.PublicKey(),
		tampered,
		sig,
		DefaultContext,
	)
	if err == nil {
		t.Fatal("tampered message should not verify")
	}
}

func TestTamperedSignature(t *testing.T) {
	privateKey, err := GenerateKey(mldsa.MLDSA44())
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("message to sign")

	sig, err := Sign(
		privateKey,
		message,
		DefaultContext,
	)
	if err != nil {
		t.Fatal(err)
	}

	tampered := append([]byte(nil), sig...)
	tampered[0] ^= 0x01

	err = Verify(
		privateKey.PublicKey(),
		message,
		tampered,
		DefaultContext,
	)
	if err == nil {
		t.Fatal("tampered signature should not verify")
	}
}

func TestContextMismatch(t *testing.T) {
	privateKey, err := GenerateKey(mldsa.MLDSA44())
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("context-sensitive message")

	sig, err := Sign(
		privateKey,
		message,
		"release-v1",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = Verify(
		privateKey.PublicKey(),
		message,
		sig,
		"payment-v1",
	)
	if err == nil {
		t.Fatal("signature should not verify with a different context")
	}
}

func TestKeySerialization(t *testing.T) {
	params := mldsa.MLDSA44()

	privateKey, err := GenerateKey(params)
	if err != nil {
		t.Fatal(err)
	}

	seed, err := ExportPrivateSeed(privateKey)
	if err != nil {
		t.Fatal(err)
	}

	if len(seed) != mldsa.PrivateKeySize {
		t.Fatalf(
			"unexpected private seed size: got %d, want %d",
			len(seed),
			mldsa.PrivateKeySize,
		)
	}

	restoredPrivateKey, err := RestorePrivateKey(params, seed)
	if err != nil {
		t.Fatal(err)
	}

	if !privateKey.Equal(restoredPrivateKey) {
		t.Fatal("restored private key does not match")
	}

	publicBytes, err := ExportPublicKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}

	restoredPublicKey, err := RestorePublicKey(
		params,
		publicBytes,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(
		privateKey.PublicKey().Bytes(),
		restoredPublicKey.Bytes(),
	) {
		t.Fatal("restored public key does not match")
	}
}

func TestInvalidPublicKeyEncoding(t *testing.T) {
	_, err := RestorePublicKey(
		mldsa.MLDSA44(),
		[]byte("invalid"),
	)
	if err == nil {
		t.Fatal("invalid public key encoding should be rejected")
	}
}
