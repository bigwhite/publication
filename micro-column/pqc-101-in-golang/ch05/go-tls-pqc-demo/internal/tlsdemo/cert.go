package tlsdemo

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"time"
)

func newTestCertificate() (tls.Certificate, *x509.Certificate, error) {
	// 生成一把 ECDSA P-256 私钥。
	privateKey, err := ecdsa.GenerateKey(
		elliptic.P256(),
		rand.Reader,
	)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	now := time.Now()

	// 创建一张仅用于本地演示的自签名证书。
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),

		Subject: pkix.Name{
			CommonName: "localhost",
		},

		NotBefore: now.Add(-time.Hour),
		NotAfter:  now.Add(24 * time.Hour),

		KeyUsage: x509.KeyUsageDigitalSignature |
			x509.KeyUsageCertSign,

		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},

		BasicConstraintsValid: true,
		IsCA:                  true,

		DNSNames: []string{
			"localhost",
		},
	}

	derBytes, err := x509.CreateCertificate(
		rand.Reader,
		template,
		template,
		&privateKey.PublicKey,
		privateKey,
	)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	// 将私钥编码为 PKCS#8 格式。
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(
		privateKey,
	)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: derBytes,
	})

	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	certificate, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	parsedCertificate, err := x509.ParseCertificate(derBytes)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	return certificate, parsedCertificate, nil
}
