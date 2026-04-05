package cmd

import (
	"github.com/urfave/cli/v2"
	"auto-proxy/internal/proxy"
)

func NewApp() *cli.App {
	proxyManager := proxy.NewManager()

	return &cli.App{
		Name:    "auto-proxy",
		Version: "0.1.0",
		Usage:   "Automatic proxy tool for accessing restricted websites",
		Commands: []*cli.Command{
			{
				Name:   "start",
				Usage:  "Start proxy service",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "host",
						Usage: "proxy server host",
						Value: "direct.miyaip.online",
					},
					&cli.IntFlag{
						Name:  "port",
						Usage: "proxy server port",
						Value: 8001,
					},
					&cli.StringFlag{
						Name:  "password",
						Usage: "proxy server password",
					},
					&cli.StringFlag{
						Name:  "method",
						Usage: "encryption method (default: aes-256-gcm)",
						Value: "aes-256-gcm",
					},
					&cli.IntFlag{
						Name:  "local-port",
						Usage: "local SOCKS5 port",
						Value: 1080,
					},
				},
				Action: func(c *cli.Context) error {
					return proxyManager.Start(c.String("host"), c.Int("port"), 
						c.String("password"), c.String("method"), c.Int("local-port"))
				},
			},
			{
				Name:   "stop",
				Usage:  "Stop proxy service",
				Action: func(c *cli.Context) error {
					return proxyManager.Stop()
				},
			},
			{
				Name:   "status",
				Usage:  "Show proxy status",
				Action: func(c *cli.Context) error {
					return proxyManager.Status()
				},
			},
			{
				Name:   "test",
				Usage:  "Test proxy connection",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "url",
						Usage: "URL to test",
						Value: "https://www.youtube.com",
					},
				},
				Action: func(c *cli.Context) error {
					return proxyManager.Test(c.String("url"))
				},
			},
			{
				Name:   "config",
				Usage:  "Manage configuration",
				Subcommands: []*cli.Command{
					{
						Name:   "set",
						Usage:  "Set configuration",
						Action: func(c *cli.Context) error {
							// TODO: config management
							return nil
						},
					},
					{
						Name:   "show",
						Usage:  "Show current configuration",
						Action: func(c *cli.Context) error {
							// TODO: show config
							return nil
						},
					},
				},
			},
		},
	}
}
