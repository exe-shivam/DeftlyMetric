# Deployment Guide - DeftlyMetric

```bash
docker compose -f compose/docker-compose.yml up -d
```

- Listens on `127.0.0.1:5454` by default.
- Persists DuckDB/SQLite state and DuckDB extensions in the `deftlymetric_data` volume (`/data`).
- Set `DEFTLYMETRIC_JWT_SECRET` and `DEFTLYMETRIC_SESSION_SECRET` in `.env` before production exposure.
- Place Caddy or Nginx in front of port `5454` for TLS termination.
- Resource limits: 2 GB memory, 2.0 CPUs configured in `compose/docker-compose.yml`.
