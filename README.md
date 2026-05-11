# http-check

HTTP endpoint health checker. Written in Go. Returns JSON with status code and response time.

## Installation
```bash
curl -LO https://github.com/javimosch/http-check/releases/latest/download/http-check-linux-amd64
chmod +x http-check-linux-amd64
sudo mv http-check-linux-amd64 /usr/local/bin/http-check
```

## Usage
```bash
http-check https://example.com
# {"url":"https://example.com","status":200,"ms":42}
```

## License
MIT — Javier Leandro Arancibia

---

This tool is a plugin for [supercli](https://github.com/javimosch/supercli) — an AI-friendly, config-driven dynamic CLI platform.
