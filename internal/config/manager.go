package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	DefaultLocalPort = 1080
	DefaultWebUIPort = 1020
	ConfigFileName   = "config.json"
)

var configDir = filepath.Join(os.Getenv("HOME"), ".auto-proxy")

// Manager 配置管理器
type Manager struct {
	config     *AppConfig
	configPath string
}

// NewManager 创建配置管理器
func NewManager() (*Manager, error) {
	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("创建配置目录失败: %v", err)
	}
	
	m := &Manager{
		configPath: filepath.Join(configDir, ConfigFileName),
	}
	
	// 加载配置
	if err := m.Load(); err != nil {
		// 如果配置不存在，创建默认配置
		m.config = m.defaultConfig()
		if err := m.Save(); err != nil {
			return nil, err
		}
	}
	
	return m, nil
}

// defaultConfig 返回默认配置
func (m *Manager) defaultConfig() *AppConfig {
	return &AppConfig{
		Servers:     []ServerConfig{},
		LocalPort:   DefaultLocalPort,
		WebUIPort:   DefaultWebUIPort,
		AllowLAN:    false,
		Mode:        "global",
		ProxyStatus: "stopped",
	}
}

// Load 加载配置
func (m *Manager) Load() error {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return err
	}
	
	m.config = &AppConfig{}
	return json.Unmarshal(data, m.config)
}

// Save 保存配置
func (m *Manager) Save() error {
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(m.configPath, data, 0644)
}

// GetConfig 获取配置
func (m *Manager) GetConfig() *AppConfig {
	return m.config
}

// AddServer 添加服务器
func (m *Manager) AddServer(server ServerConfig) error {
	if err := ValidateServer(server); err != nil {
		return err
	}

	// 检查是否已存在同名服务器
	for i, s := range m.config.Servers {
		if s.Name == server.Name {
			// 更新现有服务器
			m.config.Servers[i] = server
			return m.Save()
		}
	}
	
	// 添加新服务器
	m.config.Servers = append(m.config.Servers, server)
	
	// 如果是第一个服务器，设置为当前
	if len(m.config.Servers) == 1 {
		m.config.Current = server.Name
	}
	
	return m.Save()
}

// RemoveServer 删除服务器
func (m *Manager) RemoveServer(name string) error {
	for i, s := range m.config.Servers {
		if s.Name == name {
			m.config.Servers = append(m.config.Servers[:i], m.config.Servers[i+1:]...)
			
			// 如果删除的是当前服务器，清空当前
			if m.config.Current == name {
				m.config.Current = ""
				if len(m.config.Servers) > 0 {
					m.config.Current = m.config.Servers[0].Name
				}
			}
			
			return m.Save()
		}
	}
	
	return fmt.Errorf("服务器不存在: %s", name)
}

// GetServer 获取指定服务器
func (m *Manager) GetServer(name string) (*ServerConfig, error) {
	for _, s := range m.config.Servers {
		if s.Name == name {
			return &s, nil
		}
	}
	return nil, fmt.Errorf("服务器不存在: %s", name)
}

// GetCurrentServer 获取当前服务器
func (m *Manager) GetCurrentServer() (*ServerConfig, error) {
	if m.config.Current == "" {
		return nil, fmt.Errorf("未设置当前服务器")
	}
	return m.GetServer(m.config.Current)
}

// SetCurrent 设置当前服务器
func (m *Manager) SetCurrent(name string) error {
	if _, err := m.GetServer(name); err != nil {
		return err
	}
	
	m.config.Current = name
	return m.Save()
}

// ListServers 列出所有服务器
func (m *Manager) ListServers() []ServerConfig {
	return m.config.Servers
}

// UpdateServerLatency 更新服务器延迟
func (m *Manager) UpdateServerLatency(name string, latency int64) error {
	for i, s := range m.config.Servers {
		if s.Name == name {
			m.config.Servers[i].Latency = latency
			return m.Save()
		}
	}
	return fmt.Errorf("服务器不存在: %s", name)
}

// SetProxyStatus 设置代理状态
func (m *Manager) SetProxyStatus(status string, pid int) error {
	m.config.ProxyStatus = status
	m.config.ProxyPID = pid
	return m.Save()
}

// Import 导入配置
func (m *Manager) Import(input string) ([]ServerConfig, error) {
	servers, err := ParseConfig(input)
	if err != nil {
		return nil, err
	}
	
	// 添加所有服务器
	for _, server := range servers {
		if err := m.AddServer(server); err != nil {
			return nil, err
		}
	}
	
	return servers, nil
}
