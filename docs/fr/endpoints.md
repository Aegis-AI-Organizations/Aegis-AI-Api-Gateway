# API Gateway Aegis AI

L'API Gateway est le point d'entrée HTTP du Dashboard et des agents. Elle traduit les requêtes REST en appels gRPC vers Brain, mais ce n'est **pas** un simple proxy : elle applique aussi l'authentification et les scopes de rôle, orchestre la facturation des scans, lit la topologie directement dans la base de graphe, génère des URL de stockage présignées et applique une limitation de débit adossée à Redis.

La [référence API](/fr/docs/Swagger-API/aegis-ai-gateway-api) générée liste chaque opération avec ses schémas. Cette page résume les **59 opérations** avec leurs règles d'accès effectives. Tous les chemins ci-dessous sont préfixés par `/api`, sauf `/health` et `/install.sh`.

Les scopes de la Gateway ne sont que le premier contrôle. Brain ajoute des restrictions de rôle et de tenant, et un refus à ce niveau remonte souvent en HTTP 500 plutôt qu'en 403. Les tableaux décrivent l'accès **effectif**.

## Plateforme

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| GET | `/health`, `/api/health` | Public | Renvoie `{"status":"ok"}` ; vérifie uniquement le processus Gateway |
| GET | `/api/` | Public | Renvoie `{"service","version"}` |
| GET | `/install.sh?token=ag_...` | Public | Génère un script d'installation Linux/systemd. Le token n'est vérifié que par son préfixe, pas authentifié, et est écrit dans le script : inspectez-le avant exécution |
| GET | `/api/storage/upload-url` | Tout JWT valide | URL PUT présignée pour l'entreprise de l'appelant ; `prefix` facultatif |

## Authentification et profil

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| POST | `/api/auth/login` | Public | Renvoie `access_token` ; définit le cookie de refresh |
| POST | `/api/auth/refresh` | Cookie de refresh | Nouveau token d'accès ; le refresh token n'est **pas** renouvelé |
| POST | `/api/auth/setup-password` | Token d'invitation | Active le compte ; les owners reçoivent aussi `agent_token` |
| POST | `/api/auth/logout` | JWT | Renvoie 200 avec un message |
| GET | `/api/auth/me` | JWT | Profil incluant `company_name` |
| PUT | `/api/users/me/profile` | JWT | `name` obligatoire, `avatar_url` facultatif |
| DELETE | `/api/users/me/profile/avatar` | JWT | Supprime l'avatar |
| PUT | `/api/users/me/email` | JWT | Seul `email` est envoyé ; **aucune vérification du mot de passe** |
| PUT | `/api/users/me/password` | JWT | `old_password` et `new_password` (règles de complexité) |

## Collaborateurs (entreprise courante)

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| GET | `/api/users` | owner, admin, superadmin | L'entreprise vient du JWT ; `search` facultatif |
| POST | `/api/users/invitations` | owner, admin, superadmin | Corps `name`, `email`, `role` ; un owner ne peut attribuer que owner, operateur ou viewer |
| PATCH | `/api/users/{id}/role` | owner, admin, superadmin | On ne peut pas changer son propre rôle |
| PATCH | `/api/users/{id}/status` | owner, admin, superadmin | Envoyez `is_active` explicitement : un corps vide signifie false |
| DELETE | `/api/users/{id}` | owner, admin, superadmin | Désactivation logique, pas suppression |

## Entreprises

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| GET | `/api/companies/me` | Tout rôle | Entreprise courante ; `org_size` et `org_type` sont des noms ; `deployment_mode` peut valoir `not_configured` même si un token existe |
| PUT | `/api/companies/me` | owner, admin, superadmin | `name` obligatoire ; l'avatar n'est pas modifiable ici |
| GET | `/api/companies` | Tout rôle | Entreprise courante ; admin et superadmin voient tout |
| POST | `/api/companies` | superadmin (effectif) | Les autres rôles passent la Gateway et sont refusés par Brain en 500 |
| POST | `/api/companies/onboard` | admin, superadmin (effectif) | Crée l'entreprise et l'owner en `pending_activation`, puis envoie l'invitation |
| POST | `/api/companies/me/agent-token/rotate` | owner, admin, superadmin | Nouveau token de déploiement, affiché une fois |
| POST | `/api/companies/me/agent-token/revoke` | owner, admin, superadmin | Renvoie 204 |

## Administration

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| GET | `/api/admin/companies` | Tout rôle | Admin et superadmin voient toutes les entreprises ; `deployment_token` est vide |
| GET | `/api/admin/users` | Tout JWT | Les rôles non admin doivent passer leur propre `company_id` |
| POST | `/api/admin/users` | owner, admin, superadmin | Crée une invitation ; n'envoyez pas le champ hérité `password` |
| PATCH | `/api/admin/users/{id}/role`, `/status` | owner, admin, superadmin | Mêmes handlers que les routes collaborateurs ; `company_id` désigne la cible |
| GET | `/api/admin/audit-logs` | admin, superadmin (effectif) | `details` est une chaîne JSON ; `timestamp` est un objet protobuf brut |
| GET | `/api/admin/teams/stream` | owner, admin, superadmin | SSE avec heartbeat environ toutes les 20 secondes |
| GET | `/api/admin/topology/latest` | admin en lecture | Hôtes, relations et résumé |
| POST | `/api/admin/companies/{id}/agent-token/rotate` et `/revoke` | admin, superadmin | Token de déploiement de l'entreprise cible |

Le préfixe `/admin` n'est pas en soi un contrôle de rôle : chaque route a sa propre politique.

## Scans, vulnérabilités et topologie

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| POST | `/api/scans` | scan en écriture | Corps `target_image`, ou `scope: "topology"` avec `target_node_ids` facultatif ; renvoie `scan_id` et `status` ; 402 si le solde est insuffisant |
| GET | `/api/scans`, `/api/scans/{id}` | scan en lecture | Champs dont `target_image`, `started_at`, `company_name` et rapports Crew facultatifs |
| GET | `/api/scans/{id}/vulnerabilities` | vulnérabilités en lecture | Inclut `vuln_type`, `source`, `proof_level`, `remediation` |
| GET | `/api/vulnerabilities/{id}/evidences` | vulnérabilités en lecture | `payload_used`, `loot_data`, `captured_at` |
| GET | `/api/scans/{id}/report` | rapport en lecture | PDF ; 404 tant qu'aucun rapport n'existe |
| GET | `/api/scans/stream`, `/api/scans/{id}/stream` | scan en lecture | Événements SSE `{scan_id, status}` |
| GET | `/api/topology`, `/api/topology/latest`, `/api/infrastructure/topology` | topologie en lecture (pas viewer) | Trois alias, lus directement dans Neo4j ; seuls admin et superadmin peuvent remplacer `company_id` |

Les clients de flux d'événements peuvent passer le JWT dans le paramètre `token`. Cela fonctionne sur toute route JWT, mais les URL se retrouvent dans les logs : préférez l'en-tête `Authorization` dès que le client le permet.

## Facturation

| Méthode | Chemin | Accès | Notes |
| --- | --- | --- | --- |
| GET | `/api/billing/balance`, `/ledger`, `/stats` | owner, superadmin | `limit`/`offset` pour le ledger, `days` pour les statistiques |
| GET | `/api/admin/companies/{id}/billing/balance`, `/ledger`, `/stats` | superadmin | Mêmes formats pour une entreprise cible |
| POST | `/api/admin/companies/{id}/tokens/adjust` | superadmin (effectif) | `amount` non nul et `reason` ; un admin ne peut que déduire sur sa propre entreprise |

Le rôle `billing_client` existe encore pour compatibilité, mais n'a aucun accès à l'API de facturation et ne peut pas être attribué.

## Agents

| Méthode | Chemin | Authentification | Notes |
| --- | --- | --- | --- |
| POST | `/api/agents/register` | Token de déploiement (en-tête et corps) | Réutilisable jusqu'à rotation ou révocation |
| POST | `/api/agents/{id}/status` | Secret agent | Heartbeat, ou `UPLOAD_COMPLETE` avec `payload_key` pour démarrer l'ingestion |
| GET | `/api/agents/{id}/upload-url` | Secret agent | Renvoie `url`, `method`, `object_name` |
| GET | `/api/agents`, `/api/agents/status` | company en lecture | Seuls superadmin, admin, technicien et support peuvent passer un autre `company_id` |

Un secret agent invalide ou non concordant renvoie 403 ; un identifiant manquant renvoie 401.

## Notifications et invitations de workspace

| Method | Path | Access | Notes |
| --- | --- | --- | --- |
| GET | `/api/notifications` | Tout JWT | Paramètres `limit` et `before` (curseur RFC3339) ; renvoie `notifications` (`payload` est un objet JSON) et `unread_count` |
| POST | `/api/notifications/read` | Tout JWT | Corps `ids` (tableau) et/ou `all` (booléen) ; renvoie `unread_count` |
| GET | `/api/workspaces/invitations/{id}` | Tout JWT | Détails d'une invitation adressée à l'appelant |
| POST | `/api/workspaces/invitations/{id}/accept` | Tout JWT | Même réponse que l'acceptation par jeton |
| POST | `/api/workspaces/invitations/{id}/decline` | Tout JWT | Renvoie 204 |

## Erreurs et limites

- Lorsque Redis est disponible, chaque IP est limitée à 100 requêtes par minute et les routes agent sont aussi limitées par agent ; un dépassement renvoie 429. Le limiteur laisse passer le trafic si Redis est indisponible.
- Les refus du backend remontent souvent en 500, 404 ou 503 plutôt qu'en 403 précis. Considérez la référence générée comme le contrat des codes de statut.
- La politique d'egress réseau relève du déploiement. La Gateway joint plusieurs backends (Brain, PostgreSQL, Temporal, Redis, Neo4j, stockage objet) ; voir les pages [Infra](/fr/docs/Infra/cilium-network) pour ce qui est configuré, et non garanti.
