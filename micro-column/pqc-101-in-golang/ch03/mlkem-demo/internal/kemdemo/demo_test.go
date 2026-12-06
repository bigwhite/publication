package kemdemo

import (
	"bytes"
	"crypto/mlkem"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var output bytes.Buffer

	if err := Run(&output); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	got := output.String()

	expected := []string{
		"ML-KEM-768 key encapsulation succeeded",
		"Encapsulation key: 1184 bytes",
		"Ciphertext:        1088 bytes",
		"Shared secret:     32 bytes",
		"Alice and Bob have the same shared secret.",
	}

	for _, want := range expected {
		if !strings.Contains(got, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestDecapsulateRejectsWrongCiphertextLength(t *testing.T) {
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		t.Fatalf("GenerateKey768() error = %v", err)
	}

	// ML-KEM-768 密文长度应为 1088 字节。
	// 这里故意传入一个长度错误的密文。
	_, err = dk.Decapsulate(make([]byte, mlkem.CiphertextSize768-1))
	if err == nil {
		t.Fatal("Decapsulate() expected an error for invalid ciphertext length")
	}
}