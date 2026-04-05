package config

import "testing"

func TestValidateServerRejectsUnsupportedCipher(t *testing.T) {
	err := ValidateServer(ServerConfig{
		Type:     "shadowsocks",
		Server:   "example.com",
		Port:     8388,
		Password: "secret",
		Method:   "orwmoyumoopmoot",
	})
	if err == nil {
		t.Fatal("expected unsupported cipher to be rejected")
	}
}

func TestValidateServerAcceptsKnownCipher(t *testing.T) {
	err := ValidateServer(ServerConfig{
		Type:     "shadowsocks",
		Server:   "example.com",
		Port:     8388,
		Password: "secret",
		Method:   "aes-256-gcm",
	})
	if err != nil {
		t.Fatalf("expected known cipher to pass validation, got %v", err)
	}
}

func TestParseSimpleFormatTreatsUnknownCipherAsSocks5Relay(t *testing.T) {
	server, err := parseSimpleFormat("direct.miyaip.online:8001:sqzaceacxr:orwmoyumoopmoot")
	if err != nil {
		t.Fatalf("expected parse to succeed, got %v", err)
	}
	if server.Type != "socks5" {
		t.Fatalf("expected socks5 type, got %s", server.Type)
	}
	if server.Username != "sqzaceacxr" || server.Password != "orwmoyumoopmoot" {
		t.Fatalf("unexpected credentials: %#v", server)
	}
}
