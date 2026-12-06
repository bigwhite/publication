package main

import (
	"fmt"
	"log"

	"go-crypto-agility/internal/cryptoservice"
)

func main() {
	// 1. 从配置中选择签名算法。
	config := cryptoservice.Config{
		Algorithm: cryptoservice.AlgorithmMLDSA44,
		Context:   "software-release-v1",
	}

	if err := cryptoservice.ValidateConfig(config); err != nil {
		log.Fatal(err)
	}

	// 2. 创建签名器。
	signer, err := cryptoservice.NewSigner(config)
	if err != nil {
		log.Fatal(err)
	}

	// 3. 创建验证器。
	publicKeyBytes := signer.PublicKey()

	verifier, err := cryptoservice.NewVerifier(
		config,
		publicKeyBytes,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 4. 准备待签名数据。
	message := []byte(
		"go-crypto-agility release v1.0.0",
	)

	// 5. 生成签名。
	signature, err := signer.Sign(message)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Algorithm:", signer.Algorithm())
	fmt.Println("Public key size:", len(publicKeyBytes))
	fmt.Println("Signature size:", len(signature))

	// 6. 验证签名。
	if err := verifier.Verify(message, signature); err != nil {
		log.Fatal("verify failed: ", err)
	}

	fmt.Println("Signature verified")

	// 7. 修改消息，再次验证。
	tamperedMessage := []byte(
		"go-crypto-agility release v1.0.1",
	)

	if err := verifier.Verify(
		tamperedMessage,
		signature,
	); err == nil {
		log.Fatal("tampered message unexpectedly verified")
	}

	fmt.Println("Tampered message rejected")
}
