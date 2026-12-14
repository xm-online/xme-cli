# WireMock demo

Mock endpoints served by WireMock in Docker on `http://localhost:9090`.

| Method | Path | Response |
|---|---|---|
| ANY | `/config/api/**` with missing/unknown `X-Api-Key` | 401 `{"status":401,"error":"Unauthorized","message":"Unauthorized"}` |
| GET | `/config/api/tenants` | `["A","B"]` |
| GET | `/config/api/tenants/{tenantCode}` | `{code, description}` for A/B (case-insensitive), 404 otherwise |
| GET | `/config/api/features` | sample features list for `admin-key`; 403 for `user-a-key`/`user-b-key`; 401 if missing/unknown |
| GET | `/uaa/api/profile-info`, `/config/api/profile-info` | `{activeProfiles}` for `admin-key`; 403 for `user-a-key`/`user-b-key` (no permission); 401 if missing/unknown |
| GET | `/uaa/api/account` | `{roleKey, authorities}` chosen by `X-Api-Key` header, 401 if missing/unknown |

### API keys for `/uaa/api/account`

| X-Api-Key | roleKey | authorities |
|---|---|---|
| `admin-key` | SUPER-ADMIN | A, B |
| `user-a-key` | USER | A |
| `user-b-key` | USER | B |

To add a key: copy `mappings/uaa-account-admin.json`, change the `equalTo` value and `bodyFileName`, add the body in `__files/uaa/`, add the key to the `doesNotMatch` regex in `mappings/config-unauthorized.json`, then `docker compose restart`.

## Run

```bash
docker compose up -d        # start
docker compose restart      # reload after editing stubs
docker compose logs -f      # request log (verbose)
docker compose down         # stop
```

Admin API: `http://localhost:9090/__admin/mappings`

## Test

```bash
curl localhost:9090/config/api/tenants
curl localhost:9090/config/api/tenants/a
curl -H "X-Api-Key: admin-key" localhost:9090/uaa/api/account
```

## Structure

- `mappings/`: request matching rules (one stub per file)
- `__files/`: response bodies referenced by `bodyFileName`

## Add a tenant

1. Add `__files/tenants/C.json` with `{"code":"C","description":"..."}`.
2. Copy `mappings/tenant-a.json` to `tenant-c.json` and change the regex to `(?i:c)` and the file name to `C.json`.
3. Add `"C"` to `mappings/tenants-list.json`.
4. `docker compose restart`
