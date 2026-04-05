package proxy

import (
	"fmt"
	"net"
)

type ShadowsocksConn struct {
	conn net.Conn
}

func NewShadowsocksConn(host string, port int, password, method string) (net.Conn, error) {
	// Connect to remote proxy server
	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}

	// TODO: Implement Shadowsocket protocol handshake
	// This includes:
	// 1. Cipher initialization
	// 2. Authentication
	// 3. Stream setup

	return conn, nil
}
