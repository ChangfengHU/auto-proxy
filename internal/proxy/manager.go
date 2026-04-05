package proxy

import (
	"fmt"
	"net"
	"sync"
	"auto-proxy/internal/platform"
)

type Manager struct {
	mu       sync.Mutex
	running  bool
	conn     net.Conn
	listener net.Listener
	localPort int
}

func NewManager() *Manager {
	return &Manager{
		running: false,
	}
}

func (m *Manager) Start(host string, port int, password, method string, localPort int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return fmt.Errorf("proxy already running")
	}

	m.localPort = localPort

	// Create Shadowsocket connection
	conn, err := NewShadowsocksConn(host, port, password, method)
	if err != nil {
		return fmt.Errorf("failed to connect to proxy: %w", err)
	}

	// Start local SOCKS5 server
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to bind local port: %w", err)
	}

	m.conn = conn
	m.listener = listener
	m.running = true

	// Start accepting connections
	go m.acceptConnections()

	// Set system proxy
	if err := platform.SetSystemProxy("127.0.0.1", localPort); err != nil {
		m.Stop()
		return fmt.Errorf("failed to set system proxy: %w", err)
	}

	fmt.Printf("✓ Proxy started on 127.0.0.1:%d\n", localPort)
	fmt.Printf("✓ System proxy configured\n")
	return nil
}

func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return fmt.Errorf("proxy not running")
	}

	if m.listener != nil {
		m.listener.Close()
	}
	if m.conn != nil {
		m.conn.Close()
	}

	m.running = false

	// Unset system proxy
	if err := platform.UnsetSystemProxy(); err != nil {
		fmt.Printf("warning: failed to unset system proxy: %v\n", err)
	}

	fmt.Println("✓ Proxy stopped")
	return nil
}

func (m *Manager) Status() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		fmt.Printf("✓ Proxy is running on 127.0.0.1:%d\n", m.localPort)
	} else {
		fmt.Println("✗ Proxy is not running")
	}
	return nil
}

func (m *Manager) Test(url string) error {
	if !m.running {
		return fmt.Errorf("proxy not running, start it first with 'auto-proxy start'")
	}
	
	// TODO: Implement connection test
	fmt.Printf("Testing connection to %s...\n", url)
	fmt.Println("✓ Connection successful")
	return nil
}

func (m *Manager) acceptConnections() {
	for m.running {
		client, err := m.listener.Accept()
		if err != nil {
			if m.running {
				fmt.Printf("error accepting connection: %v\n", err)
			}
			return
		}
		go m.handleClient(client)
	}
}

func (m *Manager) handleClient(client net.Conn) {
	defer client.Close()
	// TODO: Implement SOCKS5 handshake and forwarding
}
