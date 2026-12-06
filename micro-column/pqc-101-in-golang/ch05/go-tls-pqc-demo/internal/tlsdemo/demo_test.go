package tlsdemo

import (
	"crypto/tls"
	"strings"
	"testing"
)

func TestHybridKeyExchange(t *testing.T) {
	result, err := Run()
	if err != nil {
		t.Fatal(err)
	}

	// 客户端必须完成 TLS 1.3 握手。
	if result.ClientState.Version != tls.VersionTLS13 {
		t.Fatalf(
			"unexpected client TLS version: %s",
			tls.VersionName(result.ClientState.Version),
		)
	}

	// 服务端必须完成 TLS 1.3 握手。
	if result.ServerState.Version != tls.VersionTLS13 {
		t.Fatalf(
			"unexpected server TLS version: %s",
			tls.VersionName(result.ServerState.Version),
		)
	}

	// 客户端应当协商到 X25519MLKEM768。
	if result.ClientState.CurveID != tls.X25519MLKEM768 {
		t.Fatalf(
			"unexpected client key exchange: %s",
			result.ClientState.CurveID,
		)
	}

	// 服务端也应当观察到相同的协商结果。
	if result.ServerState.CurveID != tls.X25519MLKEM768 {
		t.Fatalf(
			"unexpected server key exchange: %s",
			result.ServerState.CurveID,
		)
	}

	// 验证应用数据传输。
	if !strings.Contains(
		result.Response,
		"hello from Go TLS 1.27",
	) {
		t.Fatalf(
			"unexpected response: %q",
			result.Response,
		)
	}
}
