// +build windows

package platform

import (
	"fmt"
	"golang.org/x/sys/windows/registry"
)

const (
	regPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
)

func setSystemProxyImpl(host string, port int) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, regPath, registry.WRITE)
	if err != nil {
		return fmt.Errorf("failed to open registry: %w", err)
	}
	defer key.Close()

	proxyServer := fmt.Sprintf("%s:%d", host, port)

	// Set SOCKS proxy
	if err := key.SetStringValue("ProxyServer", proxyServer); err != nil {
		return fmt.Errorf("failed to set proxy server: %w", err)
	}

	// Enable proxy
	if err := key.SetDWordValue("ProxyEnable", 1); err != nil {
		return fmt.Errorf("failed to enable proxy: %w", err)
	}

	fmt.Println("✓ System proxy configured in registry")
	return nil
}

func unsetSystemProxyImpl() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, regPath, registry.WRITE)
	if err != nil {
		return fmt.Errorf("failed to open registry: %w", err)
	}
	defer key.Close()

	// Disable proxy
	if err := key.SetDWordValue("ProxyEnable", 0); err != nil {
		return fmt.Errorf("failed to disable proxy: %w", err)
	}

	// Remove proxy server
	if err := key.DeleteValue("ProxyServer"); err != nil {
		// Ignore if value doesn't exist
	}

	fmt.Println("✓ System proxy removed from registry")
	return nil
}
