package config

import (
	"fmt"
	"sort"
	"strings"
)

var supportedShadowsocksMethods = map[string]struct{}{
	"plain":                          {},
	"none":                           {},
	"aes-128-gcm":                    {},
	"aes-256-gcm":                    {},
	"chacha20-ietf-poly1305":         {},
	"2022-blake3-aes-128-gcm":        {},
	"2022-blake3-aes-256-gcm":        {},
	"2022-blake3-chacha20-poly1305":  {},
}

func SupportedShadowsocksMethods() []string {
	methods := make([]string, 0, len(supportedShadowsocksMethods))
	for method := range supportedShadowsocksMethods {
		methods = append(methods, method)
	}
	sort.Strings(methods)
	return methods
}

func ValidateServer(server ServerConfig) error {
	if server.Server == "" {
		return fmt.Errorf("服务器地址不能为空")
	}
	if server.Port <= 0 || server.Port > 65535 {
		return fmt.Errorf("服务器端口无效: %d", server.Port)
	}

	serverType := strings.ToLower(strings.TrimSpace(server.Type))
	if serverType == "" || serverType == "ss" || serverType == "shadowsocks" {
		if server.Password == "" {
			return fmt.Errorf("Shadowsocks 密码不能为空")
		}

		method := strings.ToLower(strings.TrimSpace(server.Method))
		if method == "" {
			method = "aes-256-gcm"
		}

		if _, ok := supportedShadowsocksMethods[method]; !ok {
			return fmt.Errorf(
				"不支持的 Shadowsocks 加密方法: %s，支持: %s",
				server.Method,
				strings.Join(SupportedShadowsocksMethods(), ", "),
			)
		}
	}

	if serverType == "socks5" {
		if server.Username == "" {
			return fmt.Errorf("SOCKS5 用户名不能为空")
		}
		if server.Password == "" {
			return fmt.Errorf("SOCKS5 密码不能为空")
		}
	}

	return nil
}
