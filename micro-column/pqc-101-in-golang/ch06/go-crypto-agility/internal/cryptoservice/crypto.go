package cryptoservice

import (
	"crypto/mldsa"
	"errors"
	"fmt"
)

const (
	AlgorithmMLDSA44 = "ML-DSA-44"
)

// Config 描述签名算法及其上下文配置。
type Config struct {
	Algorithm string
	Context   string
}

// Signer 是业务代码使用的统一签名接口。
type Signer interface {
	Algorithm() string
	PublicKey() []byte
	Sign(message []byte) ([]byte, error)
}

// Verifier 是业务代码使用的统一验证接口。
type Verifier interface {
	Algorithm() string
	Verify(message, signature []byte) error
}

// mldsaSigner 是 ML-DSA-44 的具体实现。
type mldsaSigner struct {
	privateKey *mldsa.PrivateKey
	context    string
}

func (s *mldsaSigner) Algorithm() string {
	return AlgorithmMLDSA44
}

func (s *mldsaSigner) PublicKey() []byte {
	return s.privateKey.PublicKey().Bytes()
}

func (s *mldsaSigner) Sign(message []byte) ([]byte, error) {
	return s.privateKey.Sign(
		nil,
		message,
		&mldsa.Options{
			Context: s.context,
		},
	)
}

// mldsaVerifier 是 ML-DSA-44 的具体验证实现。
type mldsaVerifier struct {
	publicKey *mldsa.PublicKey
	context   string
}

func (v *mldsaVerifier) Algorithm() string {
	return AlgorithmMLDSA44
}

func (v *mldsaVerifier) Verify(
	message []byte,
	signature []byte,
) error {
	return mldsa.Verify(
		v.publicKey,
		message,
		signature,
		&mldsa.Options{
			Context: v.context,
		},
	)
}

// NewSigner 根据配置创建签名器。
func NewSigner(config Config) (Signer, error) {
	switch config.Algorithm {
	case AlgorithmMLDSA44:
		privateKey, err := mldsa.GenerateKey(mldsa.MLDSA44())
		if err != nil {
			return nil, fmt.Errorf("generate ML-DSA key: %w", err)
		}

		return &mldsaSigner{
			privateKey: privateKey,
			context:    config.Context,
		}, nil

	default:
		return nil, fmt.Errorf(
			"unsupported signature algorithm: %s",
			config.Algorithm,
		)
	}
}

// NewVerifier 根据算法和公钥编码创建验证器。
func NewVerifier(
	config Config,
	publicKeyBytes []byte,
) (Verifier, error) {
	switch config.Algorithm {
	case AlgorithmMLDSA44:
		publicKey, err := mldsa.NewPublicKey(
			mldsa.MLDSA44(),
			publicKeyBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("parse ML-DSA public key: %w", err)
		}

		return &mldsaVerifier{
			publicKey: publicKey,
			context:   config.Context,
		}, nil

	default:
		return nil, fmt.Errorf(
			"unsupported signature algorithm: %s",
			config.Algorithm,
		)
	}
}

// ValidateConfig 在创建密码组件之前检查配置。
func ValidateConfig(config Config) error {
	if config.Algorithm == "" {
		return errors.New("signature algorithm is required")
	}

	if len(config.Context) > 255 {
		return errors.New("signature context exceeds 255 bytes")
	}

	return nil
}
