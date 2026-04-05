// +build darwin

package platform

import (
	"fmt"
	"os/exec"
)

func setSystemProxyImpl(host string, port int) error {
	// Use Wi-Fi as default network service
	service := "Wi-Fi"

	// Set SOCKS proxy
	cmd := exec.Command("networksetup", "-setsocksfirewallproxy", service, host, fmt.Sprintf("%d", port))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set SOCKS proxy: %w", err)
	}

	// Enable proxy
	cmd = exec.Command("networksetup", "-setsocksfirewallproxystate", service, "on")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to enable SOCKS proxy: %w", err)
	}

	fmt.Printf("✓ System proxy set for %s\n", service)
	return nil
}

func unsetSystemProxyImpl() error {
	service := "Wi-Fi"

	cmd := exec.Command("networksetup", "-setsocksfirewallproxystate", service, "off")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to disable SOCKS proxy: %w", err)
	}

	fmt.Printf("✓ System proxy removed for %s\n", service)
	return nil
}
