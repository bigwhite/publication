package main

import (
	"bytes"
	"crypto/mldsa"
	"fmt"
	"log"

	"go-mldsa-demo/internal/signature"
)

func main() {
	// 1. 选择 ML-DSA-44 参数集。
	params := mldsa.MLDSA44()

	// 2. 生成密钥对。
	privateKey, err := signature.GenerateKey(params)
	if err != nil {
		log.Fatal("generate key: ", err)
	}

	publicKey := privateKey.PublicKey()

	// 3. 导出公钥和私钥种子。
	publicKeyBytes, err := signature.ExportPublicKey(privateKey)
	if err != nil {
		log.Fatal("export public key: ", err)
	}

	privateSeed, err := signature.ExportPrivateSeed(privateKey)
	if err != nil {
		log.Fatal("export private seed: ", err)
	}

	fmt.Println("parameter set:", params.String())
	fmt.Println("private seed size:", len(privateSeed))
	fmt.Println("public key size:", len(publicKeyBytes))

	// 4. 从编码数据恢复密钥。
	restoredPrivateKey, err := signature.RestorePrivateKey(
		params,
		privateSeed,
	)
	if err != nil {
		log.Fatal("restore private key: ", err)
	}

	restoredPublicKey, err := signature.RestorePublicKey(
		params,
		publicKeyBytes,
	)
	if err != nil {
		log.Fatal("restore public key: ", err)
	}

	// 确认恢复后的密钥与原始密钥一致。
	if !privateKey.Equal(restoredPrivateKey) {
		log.Fatal("restored private key does not match")
	}

	if !bytes.Equal(
		publicKey.Bytes(),
		restoredPublicKey.Bytes(),
	) {
		log.Fatal("restored public key does not match")
	}

	// 5. 准备待签名消息。
	message := []byte(
		"Go 1.27 ML-DSA digital signature demonstration",
	)

	// 6. 生成数字签名。
	sig, err := signature.Sign(
		restoredPrivateKey,
		message,
		signature.DefaultContext,
	)
	if err != nil {
		log.Fatal("sign message: ", err)
	}

	fmt.Println("signature size:", len(sig))

	// 7. 验证数字签名。
	err = signature.Verify(
		restoredPublicKey,
		message,
		sig,
		signature.DefaultContext,
	)
	if err != nil {
		log.Fatal("verify signature: ", err)
	}

	fmt.Println("signature verified successfully")

	// 8. 修改消息，再次验证。
	tamperedMessage := []byte(
		"Go 1.27 ML-DSA digital signature demonstration!",
	)

	err = signature.Verify(
		restoredPublicKey,
		tamperedMessage,
		sig,
		signature.DefaultContext,
	)
	if err == nil {
		log.Fatal("tampered message unexpectedly verified")
	}

	fmt.Println("tampered message rejected")
}
