package config

import "time"

// ServerConfig 代理服务器配置
type ServerConfig struct {
	Name     string `json:"name" yaml:"name"`
	Type     string `json:"type" yaml:"type"` // shadowsocks, socks5
	Server   string `json:"server" yaml:"server"`
	Port     int    `json:"port" yaml:"port"`
	Username string `json:"username,omitempty" yaml:"username,omitempty"`
	Password string `json:"password" yaml:"password"`
	Method   string `json:"cipher" yaml:"cipher"` // 加密方法
	UUID     string `json:"uuid,omitempty" yaml:"uuid,omitempty"`
	Plugin   string `json:"plugin,omitempty" yaml:"plugin,omitempty"`
	
	// 统计信息
	Latency  int64     `json:"latency"` // 延迟(ms)
	LastTest time.Time `json:"last_test"`
}

// AppConfig 应用配置
type AppConfig struct {
	Servers     []ServerConfig `json:"servers" yaml:"servers"`
	Current     string         `json:"current" yaml:"current"` // 当前服务器名称
	LocalPort   int            `json:"local_port" yaml:"local_port"`
	WebUIPort   int            `json:"webui_port" yaml:"webui_port"`
	AllowLAN    bool           `json:"allow_lan" yaml:"allow_lan"`
	Mode        string         `json:"mode" yaml:"mode"` // global, rule, direct
	
	// 运行时状态
	ProxyPID    int    `json:"proxy_pid,omitempty"`
	ProxyStatus string `json:"proxy_status"` // running, stopped
}

// ClashConfig Clash 配置格式
type ClashConfig struct {
	Port      int                      `yaml:"port"`
	SocksPort int                      `yaml:"socks-port"`
	MixedPort int                      `yaml:"mixed-port"`
	AllowLAN  bool                     `yaml:"allow-lan"`
	Mode      string                   `yaml:"mode"`
	Proxies   []map[string]interface{} `yaml:"proxies"`
}
