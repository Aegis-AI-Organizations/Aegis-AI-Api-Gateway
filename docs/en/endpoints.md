# Aegis AI API Gateway

The API Gateway is the HTTP entry point for the Dashboard and agents. It translates REST requests into calls to the Brain over gRPC, but it is **not** a pure proxy: it also applies authentication and role scopes, orchestrates scan billing, reads the topology directly from the graph database, generates presigned storage URLs and applies Redis-backed rate limiting.

The generated [API reference](/docs/Swagger-API/aegis-ai-gateway-api) lists every operation with its schemas. This page summarizes all **59 operations**, with their effective access rules. Every path below is prefixed with `/api`, except `/health` and `/install.sh`.

Gateway scopes are only the first check. The Brain adds role and tenant restrictions, and a refusal there often surfaces as HTTP 500 rather than 403. The tables describe the **effective** access.

## Platform

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/health`, `/api/health` | Public | Returns `{"status":"ok"}`; checks the Gateway process only |
| GET | `/api/` | Public | Returns `{"service","version"}` |
| GET | `/install.sh?token=ag_...` | Public | Generates a Linux/systemd install script. The token is only prefix-checked, not authenticated, and is written into the script: inspect before running |
| GET | `/api/storage/upload-url` | Any valid JWT | Presigned PUT URL for the caller's company; optional `prefix` |

## Authentication and profile

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| POST | `/api/auth/login` | Public | Returns `access_token`; sets the refresh cookie |
| POST | `/api/auth/refresh` | Refresh cookie | New access token; the refresh token is **not** rotated |
| POST | `/api/auth/setup-password` | Invitation token | Activates the account; owners also receive `agent_token` |
| POST | `/api/auth/logout` | JWT | Returns 200 with a message |
| GET | `/api/auth/me` | JWT | Profile including `company_name` |
| PUT | `/api/users/me/profile` | JWT | `name` required, optional `avatar_url` |
| DELETE | `/api/users/me/profile/avatar` | JWT | Removes the avatar |
| PUT | `/api/users/me/email` | JWT | Only `email` is sent; **no password verification** |
| PUT | `/api/users/me/password` | JWT | `old_password` and `new_password` (complexity rules apply) |

## Collaborators (own company)

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/api/users` | owner, admin, superadmin | Company comes from the JWT; optional `search` |
| POST | `/api/users/invitations` | owner, admin, superadmin | Body `name`, `email`, `role`; owners may assign owner, operateur or viewer only |
| PATCH | `/api/users/{id}/role` | owner, admin, superadmin | Cannot change your own role |
| PATCH | `/api/users/{id}/status` | owner, admin, superadmin | Send `is_active` explicitly: an empty body means false |
| DELETE | `/api/users/{id}` | owner, admin, superadmin | Soft deactivation, not deletion |

## Companies

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/api/companies/me` | Any role | Current company; `org_size` and `org_type` are names; `deployment_mode` may read `not_configured` even when a token exists |
| PUT | `/api/companies/me` | owner, admin, superadmin | `name` required; the avatar cannot be changed here |
| GET | `/api/companies` | Any role | Own company; admin and superadmin see all |
| POST | `/api/companies` | superadmin (effective) | Other roles pass the Gateway and are refused by Brain with 500 |
| POST | `/api/companies/onboard` | admin, superadmin (effective) | Creates company and owner in `pending_activation`, then sends the invitation |
| POST | `/api/companies/me/agent-token/rotate` | owner, admin, superadmin | New deployment token, shown once |
| POST | `/api/companies/me/agent-token/revoke` | owner, admin, superadmin | Returns 204 |

## Administration

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/api/admin/companies` | Any role | Admin and superadmin see all companies; `deployment_token` is empty |
| GET | `/api/admin/users` | Any JWT | Non-admin roles must pass their own `company_id` |
| POST | `/api/admin/users` | owner, admin, superadmin | Creates an invitation; do not send the legacy `password` |
| PATCH | `/api/admin/users/{id}/role`, `/status` | owner, admin, superadmin | Same handlers as the collaborator routes; `company_id` selects the target |
| GET | `/api/admin/audit-logs` | admin, superadmin (effective) | `details` is a JSON string; `timestamp` is a raw protobuf object |
| GET | `/api/admin/teams/stream` | owner, admin, superadmin | SSE with heartbeat about every 20 seconds |
| GET | `/api/admin/topology/latest` | admin read | Hosts, relations and summary |
| POST | `/api/admin/companies/{id}/agent-token/rotate` and `/revoke` | admin, superadmin | Target company deployment token |

The `/admin` prefix is not itself a role gate: each route has its own policy.

## Scans, findings and topology

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| POST | `/api/scans` | scan write | Body `target_image`, or `scope: "topology"` with optional `target_node_ids`; returns `scan_id` and `status`; 402 when the balance is insufficient |
| GET | `/api/scans`, `/api/scans/{id}` | scan read | Fields include `target_image`, `started_at`, `company_name` and optional Crew reports |
| GET | `/api/scans/{id}/vulnerabilities` | findings read | Includes `vuln_type`, `source`, `proof_level`, `remediation` |
| GET | `/api/vulnerabilities/{id}/evidences` | findings read | `payload_used`, `loot_data`, `captured_at` |
| GET | `/api/scans/{id}/report` | report read | PDF; 404 until a report exists |
| GET | `/api/scans/stream`, `/api/scans/{id}/stream` | scan read | SSE events with `{scan_id, status}` |
| GET | `/api/topology`, `/api/topology/latest`, `/api/infrastructure/topology` | topology read (not viewer) | Three aliases, read directly from Neo4j; only admin and superadmin may override `company_id` |

Event-stream clients may pass the JWT as a `token` query parameter. This works on every JWT route, but URLs end up in logs: prefer the `Authorization` header wherever the client allows it.

## Billing

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/api/billing/balance`, `/ledger`, `/stats` | owner, superadmin | `limit`/`offset` for the ledger, `days` for stats |
| GET | `/api/admin/companies/{id}/billing/balance`, `/ledger`, `/stats` | superadmin | Same shapes for a target company |
| POST | `/api/admin/companies/{id}/tokens/adjust` | superadmin (effective) | Non-zero `amount` and a `reason`; an admin can only deduct from their own company |

The `billing_client` role still exists for compatibility but has no billing API access and cannot be assigned.

## Agents

| Method | Path | Auth | Notes |
| --- | --- | --- | --- |
| POST | `/api/agents/register` | Deployment token (header and body) | Reusable until rotation or revocation |
| POST | `/api/agents/{id}/status` | Agent secret | Heartbeat, or `UPLOAD_COMPLETE` with `payload_key` to start ingestion |
| GET | `/api/agents/{id}/upload-url` | Agent secret | Returns `url`, `method`, `object_name` |
| GET | `/api/agents`, `/api/agents/status` | company read | Only superadmin, admin, technicien and support may pass another `company_id` |

An invalid or mismatched agent secret returns 403; a missing credential returns 401.

## Notifications and workspace invitations

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/api/notifications` | Any JWT | Query `limit` and `before` (RFC3339 cursor); returns `notifications` (`payload` is a JSON object) and `unread_count` |
| POST | `/api/notifications/read` | Any JWT | Body `ids` (array) and/or `all` (bool); returns `unread_count` |
| GET | `/api/workspaces/invitations/{id}` | Any JWT | Invitation details addressed to the caller |
| POST | `/api/workspaces/invitations/{id}/accept` | Any JWT | Same response as the token-based accept |
| POST | `/api/workspaces/invitations/{id}/decline` | Any JWT | Returns 204 |

## Errors and limits

- When Redis is available, each IP is limited to 100 requests per minute and agent routes are also limited per agent; excess returns 429. The limiter lets traffic through if Redis is unavailable.
- Backend refusals frequently map to 500, 404 or 503 rather than a precise 403. Treat the generated reference as the contract for status codes.
- Network egress policy is a deployment matter. The Gateway reaches several backends (Brain, PostgreSQL, Temporal, Redis, Neo4j, object storage); see the [Infra](/docs/Infra/cilium-network) pages for what is configured, not guaranteed.
