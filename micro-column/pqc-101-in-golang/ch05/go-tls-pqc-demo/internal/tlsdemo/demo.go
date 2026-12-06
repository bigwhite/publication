package tlsdemo

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
)

type Result struct {
	ClientState tls.ConnectionState
	ServerState tls.ConnectionState
	Response    string
}

type serverResult struct {
	state tls.ConnectionState
	err   error
}

func Run() (Result, error) {
	var result Result

	// 1. 生成本地测试证书。
	certificate, parsedCertificate, err := newTestCertificate()
	if err != nil {
		return result, fmt.Errorf("create certificate: %w", err)
	}

	// 2. 创建 TCP 监听器。
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return result, fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	// 3. 创建客户端信任根。
	roots := x509.NewCertPool()
	roots.AddCert(parsedCertificate)

	// 4. 显式配置混合密钥交换组。
	//
	// 同时保留 X25519 作为传统兼容选项。
	// Go 内部有自己的算法优先级，切片顺序不决定优先级。
	curvePreferences := []tls.CurveID{
		tls.X25519MLKEM768,
		tls.X25519,
	}

	// 5. 配置服务端 TLS。
	serverConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,

		Certificates: []tls.Certificate{
			certificate,
		},

		CurvePreferences: curvePreferences,
	}

	// 6. 配置客户端 TLS。
	clientConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,

		ServerName: "localhost",
		RootCAs:    roots,

		CurvePreferences: curvePreferences,
	}

	serverResults := make(chan serverResult, 1)

	// 7. 启动服务端。
	go func() {
		rawConn, err := listener.Accept()
		if err != nil {
			serverResults <- serverResult{err: err}
			return
		}

		conn := tls.Server(rawConn, serverConfig)
		defer conn.Close()

		if err := conn.Handshake(); err != nil {
			serverResults <- serverResult{
				err: fmt.Errorf("server handshake: %w", err),
			}
			return
		}

		// 记录实际协商结果。
		state := conn.ConnectionState()

		// 接收客户端发送的数据。
		reader := bufio.NewReader(conn)

		message, err := reader.ReadString('\n')
		if err != nil {
			serverResults <- serverResult{
				err: fmt.Errorf("server read: %w", err),
			}
			return
		}

		// 返回响应。
		response := "server received: " + message

		if _, err := fmt.Fprint(conn, response); err != nil {
			serverResults <- serverResult{
				err: fmt.Errorf("server write: %w", err),
			}
			return
		}

		serverResults <- serverResult{
			state: state,
		}
	}()

	// 8. 客户端发起 TLS 连接。
	conn, err := tls.Dial(
		"tcp",
		listener.Addr().String(),
		clientConfig,
	)
	if err != nil {
		return result, fmt.Errorf("client dial: %w", err)
	}
	defer conn.Close()

	// 9. 获取客户端侧握手状态。
	result.ClientState = conn.ConnectionState()

	// 10. 发送应用数据。
	message := "hello from Go TLS 1.27"

	if _, err := fmt.Fprintln(conn, message); err != nil {
		return result, fmt.Errorf("client write: %w", err)
	}

	// 11. 读取服务端响应。
	reader := bufio.NewReader(conn)

	response, err := reader.ReadString('\n')
	if err != nil {
		return result, fmt.Errorf("client read: %w", err)
	}

	result.Response = response

	// 12. 获取服务端侧握手状态。
	server := <-serverResults

	if server.err != nil {
		return result, server.err
	}

	result.ServerState = server.state

	return result, nil
}
