#!/usr/bin/env python3
import argparse
import json
from pathlib import Path


SUPPORTED_SS_METHODS = {
    "plain",
    "none",
    "aes-128-gcm",
    "aes-256-gcm",
    "chacha20-ietf-poly1305",
    "2022-blake3-aes-128-gcm",
    "2022-blake3-aes-256-gcm",
    "2022-blake3-chacha20-poly1305",
}


def parse_spec(spec: str) -> dict:
    parts = spec.strip().split(":", 3)
    if len(parts) != 4:
        raise ValueError("spec must be host:port:password:method or host:port:username:password")

    host, port_str, third, fourth = parts
    port = int(port_str)

    if fourth.lower() in SUPPORTED_SS_METHODS:
        return {
            "name": f"{host}:{port}",
            "type": "shadowsocks",
            "server": host,
            "port": port,
            "password": third,
            "cipher": fourth,
            "latency": 0,
            "last_test": "0001-01-01T00:00:00Z",
        }

    return {
        "name": f"{host}:{port}",
        "type": "socks5",
        "server": host,
        "port": port,
        "username": third,
        "password": fourth,
        "cipher": "",
        "latency": 0,
        "last_test": "0001-01-01T00:00:00Z",
    }


def load_config(path: Path) -> dict:
    if path.exists():
        return json.loads(path.read_text(encoding="utf-8"))
    return {
        "servers": [],
        "current": "",
        "local_port": 1080,
        "webui_port": 1020,
        "allow_lan": False,
        "mode": "global",
        "proxy_status": "stopped",
    }


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--config", required=True, help="Path to config.json")
    parser.add_argument("--spec", required=True, help="host:port:password:method or host:port:username:password")
    parser.add_argument("--allow-lan", default="false", choices=["true", "false"])
    parser.add_argument("--local-port", type=int, default=1080)
    parser.add_argument("--webui-port", type=int, default=1020)
    args = parser.parse_args()

    config_path = Path(args.config).expanduser()
    config_path.parent.mkdir(parents=True, exist_ok=True)

    data = load_config(config_path)
    server = parse_spec(args.spec)

    servers = data.get("servers", [])
    replaced = False
    for idx, existing in enumerate(servers):
        if existing.get("name") == server["name"]:
            servers[idx] = server
            replaced = True
            break
    if not replaced:
        servers.append(server)

    data["servers"] = servers
    data["current"] = server["name"]
    data["allow_lan"] = args.allow_lan == "true"
    data["local_port"] = args.local_port
    data["webui_port"] = args.webui_port

    config_path.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps(data, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
