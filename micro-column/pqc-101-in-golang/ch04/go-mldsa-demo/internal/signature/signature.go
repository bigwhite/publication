package signature

import (
	"crypto/mldsa"
	"errors"
)

const (
	// DefaultContext 用于区分本示例中的签名用途。
	DefaultContext = "go-mldsa-demo-v1"
)

// GenerateKey 生成指定参数集的 ML-DSA 私钥。
func GenerateKey(
	params mldsa.Parameters,
) (*mldsa.PrivateKey, error) {
	return mldsa.GenerateKey(params)
}

// Sign 使用 ML-DSA 私钥对消息进行签名。
func Sign(
	privateKey *mldsa.PrivateKey,
	message []byte,
	context string,
) ([]byte, error) {
	if privateKey == nil {
		return nil, errors.New("nil private key")
	}

	opts := &mldsa.Options{
		Context: context,
	}

	return privateKey.Sign(nil, message, opts)
}

// Verify 使用 ML-DSA 公钥验证签名。
func Verify(
	publicKey *mldsa.PublicKey,
	message []byte,
	signature []byte,
	context string,
) error {
	if publicKey == nil {
		return errors.New("nil public key")
	}

	opts := &mldsa.Options{
		Context: context,
	}

	return mldsa.Verify(
		publicKey,
		message,
		signature,
		opts,
	)
}

// ExportPrivateSeed 导出用于恢复私钥的 32 字节种子。
func ExportPrivateSeed(
	privateKey *mldsa.PrivateKey,
) ([]byte, error) {
	if privateKey == nil {
		return nil, errors.New("nil private key")
	}

	return privateKey.Bytes(), nil
}

// RestorePrivateKey 从种子恢复 ML-DSA 私钥。
func RestorePrivateKey(
	params mldsa.Parameters,
	seed []byte,
) (*mldsa.PrivateKey, error) {
	return mldsa.NewPrivateKey(params, seed)
}

// ExportPublicKey 导出公钥编码。
func ExportPublicKey(
	privateKey *mldsa.PrivateKey,
) ([]byte, error) {
	if privateKey == nil {
		return nil, errors.New("nil private key")
	}

	return privateKey.PublicKey().Bytes(), nil
}

// RestorePublicKey 从编码恢复公钥。
func RestorePublicKey(
	params mldsa.Parameters,
	encoded []byte,
) (*mldsa.PublicKey, error) {
	return mldsa.NewPublicKey(params, encoded)
}
