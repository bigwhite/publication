package main

import (
	"fmt"
	"log"

	"crypto/tls"

	"go-tls-pqc-demo/internal/tlsdemo"
)

func main() {
	result, err := tlsdemo.Run()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("TLS client state:")
	printState(result.ClientState)

	fmt.Println()

	fmt.Println("TLS server state:")
	printState(result.ServerState)

	fmt.Println()
	fmt.Println("Application response:")
	fmt.Print(result.Response)
}

func printState(state tls.ConnectionState) {
	fmt.Println("Handshake complete:", state.HandshakeComplete)
	fmt.Println("TLS version:", tls.VersionName(state.Version))
	fmt.Println("Cipher suite:", tls.CipherSuiteName(state.CipherSuite))
	fmt.Println("Key exchange:", state.CurveID.String())
	fmt.Println("Did resume:", state.DidResume)
}
