---
name: auto-proxy-vpn
description: Build, deploy, start, stop, and verify the Auto Proxy project as a working VPN/proxy service. Use when the user wants Codex to enable proxy access with this repository, import relay configs like host:port:username:password or Shadowsocks configs like host:port:password:method or ss://..., deploy locally or to a remote Linux host, and confirm success by showing exit IP and city.
---

# Auto Proxy VPN

Use this skill only inside the `auto-proxy` repository or when the repo is available locally.

## What this skill does

- Builds and runs the Go service in this repo.
- Interprets 4-part configs correctly:
  - `host:port:password:method` and known Shadowsocks ciphers => `shadowsocks`
  - `host:port:username:password` and unknown fourth field => upstream `socks5` relay
- Supports local runs and remote Linux deployment.
- Treats startup as successful only if the service reports `running: true` and returns `proxy_ip` plus `proxy_city` or `proxy_country`.

## Trigger phrases

Use this skill when the user asks to:

- “启动代理 / 开 VPN / 实现 VPN”
- “部署到远程机器”
- “导入代理配置”
- “显示出口 IP / 城市”
- “排查代理启动失败”
- “用这台机器做代理中转”

## Workflow

1. Inspect current repo state with:
   - `go test ./...`
   - `go build -o /tmp/auto-proxy-check .`
2. Identify proxy type from user config:
   - If input is `ss://...`, use Shadowsocks.
   - If input is `host:port:password:method` and `method` is one of:
     - `aes-128-gcm`
     - `aes-256-gcm`
     - `chacha20-ietf-poly1305`
     - `2022-blake3-aes-128-gcm`
     - `2022-blake3-aes-256-gcm`
     - `2022-blake3-chacha20-poly1305`
     - `none`
     - `plain`
     then treat it as Shadowsocks.
   - Otherwise treat `host:port:username:password` as upstream `socks5`.
3. Write config deterministically with `scripts/set_server.py`.
4. Start the service:
   - Local: run `./auto-proxy daemon`
   - Remote Linux: build `auto-proxy-linux`, upload binary and `web/index.html`, then run the binary with `nohup`
5. Set `allow_lan=true` when the user wants to use the proxy from another machine.
6. Verify with `/api/proxy/status`.

## Local run

Use this sequence:

```bash
go test ./...
go build -o auto-proxy .
python3 .codex/skills/auto-proxy-vpn/scripts/set_server.py \
  --config ~/.auto-proxy/config.json \
  --spec 'host:port:username:password' \
  --allow-lan false
./auto-proxy daemon
```

Then check:

```bash
curl http://127.0.0.1:1020/api/proxy/status
```

Do not call the setup complete unless:

- `running` is `true`
- `proxy_ip` is non-empty
- `proxy_city` or `proxy_country` is non-empty

## Remote Linux deploy

Prefer the repo’s binary deployment pattern instead of Docker when:

- Docker Hub access is flaky
- the user needs a quick remote demo
- the proxy type is upstream `socks5`

Sequence:

```bash
GOOS=linux GOARCH=amd64 go build -o auto-proxy-linux .
scp auto-proxy-linux <user>@<host>:<remote_dir>/auto-proxy.new
scp web/index.html <user>@<host>:<remote_dir>/web/index.html
scp .codex/skills/auto-proxy-vpn/scripts/set_server.py <user>@<host>:<remote_dir>/set_server.py
ssh <user>@<host> 'python3 <remote_dir>/set_server.py --config /root/.auto-proxy/config.json --spec "host:port:username:password" --allow-lan true'
ssh <user>@<host> 'mv <remote_dir>/auto-proxy.new <remote_dir>/auto-proxy && chmod +x <remote_dir>/auto-proxy'
ssh <user>@<host> 'pkill -f "<remote_dir>/auto-proxy daemon" || true'
ssh <user>@<host> 'cd <remote_dir> && nohup ./auto-proxy daemon > logs/auto-proxy.log 2>&1 < /dev/null &'
```

Then verify:

```bash
curl http://<host>:1020/api/proxy/status
```

## Validation rules

- A listening `1080` port alone is not enough.
- A successful import alone is not enough.
- A successful start response alone is not enough.
- The accepted success condition is:
  - `running: true`
  - `proxy_ip` present
  - `proxy_city` or `proxy_country` present

## Failure mapping

- `invalid value ... for --encrypt-method`:
  - The config was interpreted as Shadowsocks but is not a valid SS cipher.
  - Re-check if the input is actually `socks5` relay credentials.
- `connection refused` on local `1080` during startup:
  - The child proxy exited before local readiness.
  - Inspect logs and validate the protocol type.
- `代理出口检测失败`:
  - The local relay may be up, but outbound proxying is not working.
  - Keep the proxy in failed state and show the real error.

## Notes

- For Shadowsocks, `ss-local` must exist on `PATH`.
- For upstream `socks5`, no external binary is required.
- When showing status to the user, always include:
  - current server
  - local listen address
  - exit IP
  - exit city/country
