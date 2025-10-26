# Word of Wisdom TCP Server

TCP server with Proof of Work (PoW) protection against DDoS attacks.

## Quick Start - Docker

```bash
docker-compose up server
docker-compose run --rm client
```

## Protocol

1. Client connects to server
2. Server sends PoW challenge
3. Client solves challenge
4. Server verifies and sends quote

## Configuration

Edit `config/config.json`:
- `difficulty`: PoW difficulty (default: 4)
- `ttl`: Challenge timeout (default: 5m)
