# Legacy deployment notes

This repository has no approved production target. The default Compose stack keeps the API on loopback and the broker and databases private. Do not infer active endpoints from migration notes.

The historical `docker-compose.prod.yml` is only an overlay. Before considering it, provide a private `.env.prod` based on `.env.example`, unique passwords (including Redis), an authenticated broker with matching `mosquitto_config/passwd` and `mosquitto_config/acl`, and verified backups. Do not commit any of these files. Validate without printing interpolated values:

```sh
docker compose --env-file .env.prod -f docker-compose.yml -f docker-compose.prod.yml config -q
```

This validates configuration only. Do not use the historical deployment scripts for a new installation without an operational review. See [local instructions](README.md).
