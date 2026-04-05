package config

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ParseConfig 智能解析多种配置格式
func ParseConfig(input string) ([]ServerConfig, error) {
	input = strings.TrimSpace(input)
	
	// 1. 检查是否是 URL（订阅链接）
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		return parseSubscription(input)
	}
	
	// 2. 检查是否是 ss:// 协议
	if strings.HasPrefix(input, "ss://") {
		server, err := parseShadowsocksURI(input)
		if err != nil {
			return nil, err
		}
		return []ServerConfig{server}, nil
	}
	
	// 3. 检查是否是 YAML 格式
	if strings.Contains(input, "proxies:") || strings.Contains(input, "server:") {
		return parseClashYAML(input)
	}
	
	// 4. 检查是否是 JSON 格式
	if strings.HasPrefix(input, "{") || strings.HasPrefix(input, "[") {
		return parseJSON(input)
	}
	
	// 5. 尝试简化格式：
	//    Shadowsocks: host:port:password:method
	//    SOCKS5 中转: host:port:username:password
	if strings.Count(input, ":") >= 3 {
		server, err := parseSimpleFormat(input)
		if err != nil {
			return nil, err
		}
		return []ServerConfig{server}, nil
	}
	
	return nil, fmt.Errorf("无法识别的配置格式")
}

// parseSimpleFormat 解析简化格式：
// 1. Shadowsocks: host:port:password:method
// 2. SOCKS5 中转: host:port:username:password
func parseSimpleFormat(input string) (ServerConfig, error) {
	parts := strings.SplitN(input, ":", 4)
	if len(parts) < 4 {
		return ServerConfig{}, fmt.Errorf("格式错误，应为 host:port:password:method 或 host:port:username:password")
	}
	
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		return ServerConfig{}, fmt.Errorf("端口格式错误: %v", err)
	}

	if _, ok := supportedShadowsocksMethods[strings.ToLower(strings.TrimSpace(parts[3]))]; ok {
		return ServerConfig{
			Name:     fmt.Sprintf("%s:%d", parts[0], port),
			Type:     "shadowsocks",
			Server:   parts[0],
			Port:     port,
			Password: parts[2],
			Method:   parts[3],
		}, nil
	}

	return ServerConfig{
		Name:     fmt.Sprintf("%s:%d", parts[0], port),
		Type:     "socks5",
		Server:   parts[0],
		Port:     port,
		Username: parts[2],
		Password: parts[3],
	}, nil
}

// parseShadowsocksURI 解析 ss:// 格式
func parseShadowsocksURI(uri string) (ServerConfig, error) {
	// ss://base64(method:password)@server:port#name
	uri = strings.TrimPrefix(uri, "ss://")
	
	var name string
	if idx := strings.Index(uri, "#"); idx != -1 {
		name = uri[idx+1:]
		uri = uri[:idx]
	}
	
	parts := strings.SplitN(uri, "@", 2)
	if len(parts) != 2 {
		return ServerConfig{}, fmt.Errorf("无效的 ss:// 格式")
	}
	
	// 解码 base64
	decoded, err := base64.URLEncoding.DecodeString(parts[0])
	if err != nil {
		decoded, err = base64.StdEncoding.DecodeString(parts[0])
		if err != nil {
			return ServerConfig{}, fmt.Errorf("base64解码失败: %v", err)
		}
	}
	
	methodPass := strings.SplitN(string(decoded), ":", 2)
	if len(methodPass) != 2 {
		return ServerConfig{}, fmt.Errorf("解析加密方法和密码失败")
	}
	
	serverPort := strings.SplitN(parts[1], ":", 2)
	if len(serverPort) != 2 {
		return ServerConfig{}, fmt.Errorf("解析服务器地址失败")
	}
	
	port, err := strconv.Atoi(serverPort[1])
	if err != nil {
		return ServerConfig{}, fmt.Errorf("端口格式错误: %v", err)
	}
	
	if name == "" {
		name = fmt.Sprintf("%s:%d", serverPort[0], port)
	}
	
	return ServerConfig{
		Name:     name,
		Type:     "shadowsocks",
		Server:   serverPort[0],
		Port:     port,
		Password: methodPass[1],
		Method:   methodPass[0],
	}, nil
}

// parseClashYAML 解析 Clash YAML 配置
func parseClashYAML(input string) ([]ServerConfig, error) {
	var clash ClashConfig
	if err := yaml.Unmarshal([]byte(input), &clash); err != nil {
		return nil, fmt.Errorf("YAML解析失败: %v", err)
	}
	
	var servers []ServerConfig
	for _, proxy := range clash.Proxies {
		server := ServerConfig{
			Type: getString(proxy, "type"),
			Name: getString(proxy, "name"),
			Server: getString(proxy, "server"),
			Port: getInt(proxy, "port"),
		}
		
		switch server.Type {
		case "ss", "shadowsocks":
			server.Type = "shadowsocks"
			server.Password = getString(proxy, "password")
			server.Method = getString(proxy, "cipher")
		case "socks5":
			server.Type = "socks5"
			server.Username = getString(proxy, "username")
			server.Password = getString(proxy, "password")
		}
		
		if server.Name == "" {
			server.Name = fmt.Sprintf("%s:%d", server.Server, server.Port)
		}
		
		servers = append(servers, server)
	}
	
	return servers, nil
}

// parseJSON 解析 JSON 配置
func parseJSON(input string) ([]ServerConfig, error) {
	var servers []ServerConfig
	if err := json.Unmarshal([]byte(input), &servers); err != nil {
		// 尝试解析单个服务器
		var server ServerConfig
		if err2 := json.Unmarshal([]byte(input), &server); err2 != nil {
			return nil, fmt.Errorf("JSON解析失败: %v", err)
		}
		return []ServerConfig{server}, nil
	}
	return servers, nil
}

// parseSubscription 解析订阅链接
func parseSubscription(subscribeURL string) ([]ServerConfig, error) {
	resp, err := http.Get(subscribeURL)
	if err != nil {
		return nil, fmt.Errorf("获取订阅失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取订阅内容失败: %v", err)
	}
	
	content := string(body)
	
	// 尝试 base64 解码
	if decoded, err := base64.StdEncoding.DecodeString(content); err == nil {
		content = string(decoded)
	}
	
	// 按行分割处理
	lines := strings.Split(content, "\n")
	var servers []ServerConfig
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		
		if strings.HasPrefix(line, "ss://") {
			if server, err := parseShadowsocksURI(line); err == nil {
				servers = append(servers, server)
			}
		}
	}
	
	if len(servers) == 0 {
		return nil, fmt.Errorf("订阅中没有找到有效的服务器配置")
	}
	
	return servers, nil
}

// 辅助函数
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getInt(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		case string:
			if i, err := strconv.Atoi(val); err == nil {
				return i
			}
		}
	}
	return 0
}

// GenerateShareLink 生成分享链接
func GenerateShareLink(server ServerConfig) string {
	if server.Type == "shadowsocks" {
		// ss://base64(method:password)@server:port#name
		auth := fmt.Sprintf("%s:%s", server.Method, server.Password)
		encoded := base64.URLEncoding.EncodeToString([]byte(auth))
		name := url.QueryEscape(server.Name)
		return fmt.Sprintf("ss://%s@%s:%d#%s", encoded, server.Server, server.Port, name)
	}
	return ""
}
