package kemdemo

import (
	"crypto/mlkem"
	"crypto/subtle"
	"fmt"
	"io"
)

// Run 模拟 Alice 和 Bob 使用 ML-KEM-768 建立共享秘密。
func Run(w io.Writer) error {
	// Step 1：Bob 生成 ML-KEM-768 密钥对。
	// dk 是解封装私钥，必须由 Bob 保密保存。
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		return fmt.Errorf("generate ML-KEM key: %w", err)
	}

	// Step 2：Bob 导出封装公钥，并发送给 Alice。
	ekBytes := dk.EncapsulationKey().Bytes()

	// Step 3：Alice 使用 Bob 的公钥进行封装。
	// 返回共享秘密和密文。
	aliceSecret, ciphertext, err := encapsulate(ekBytes)
	if err != nil {
		return fmt.Errorf("encapsulate shared secret: %w", err)
	}

	// Step 4：Bob 使用私钥和收到的密文进行解封装。
	bobSecret, err := dk.Decapsulate(ciphertext)
	if err != nil {
		return fmt.Errorf("decapsulate shared secret: %w", err)
	}

	// Step 5：以常量时间方式比较双方得到的共享秘密。
	if subtle.ConstantTimeCompare(aliceSecret, bobSecret) != 1 {
		return fmt.Errorf("shared secrets do not match")
	}

	// 输出仅包含长度和结果，不输出密钥内容。
	if _, err := fmt.Fprintln(w, "ML-KEM-768 key encapsulation succeeded"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Encapsulation key: %d bytes\n", len(ekBytes)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Ciphertext:        %d bytes\n", len(ciphertext)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Shared secret:     %d bytes\n", len(aliceSecret)); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Alice and Bob have the same shared secret."); err != nil {
		return err
	}

	return nil
}

// encapsulate 模拟 Alice 使用 Bob 的公钥封装共享秘密。
func encapsulate(ekBytes []byte) (sharedSecret, ciphertext []byte, err error) {
	// 从字节编码中解析 ML-KEM-768 封装公钥。
	ek, err := mlkem.NewEncapsulationKey768(ekBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse encapsulation key: %w", err)
	}

	// 生成共享秘密和对应密文。
	sharedSecret, ciphertext = ek.Encapsulate()

	return sharedSecret, ciphertext, nil
}