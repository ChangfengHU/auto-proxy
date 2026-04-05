// +build linux

package platform

import (
	"fmt"
	"os"
)

func setSystemProxyImpl(host string, port int) error {
	proxyURL := fmt.Sprintf("socks5://%s:%d", host, port)

	// Set environment variables
	if err := os.Setenv("http_proxy", proxyURL); err != nil {
		return err
	}
	if err := os.Setenv("https_proxy", proxyURL); err != nil {
		return err
	}
	if err := os.Setenv("ftp_proxy", proxyURL); err != nil {
		return err
	}

	fmt.Printf("✓ Environment variables set: %s\n", proxyURL)
	fmt.Println("note: Linux doesn't have global proxy settings. Set them in ~/.bashrc for persistence:")
	fmt.Printf("  export http_proxy=%s\n", proxyURL)
	fmt.Printf("  export https_proxy=%s\n", proxyURL)

	return nil
}

func unsetSystemProxyImpl() error {
	os.Unsetenv("http_proxy")
	os.Unsetenv("https_proxy")
	os.Unsetenv("ftp_proxy")

	fmt.Println("✓ Environment variables cleared")
	fmt.Println("note: Remove proxy settings from ~/.bashrc if they exist")
	return nil
}
