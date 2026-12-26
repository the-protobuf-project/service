# Annotations

The `service.v1` options this plugin reads, from [`protobuf/service/v1`](../protobuf/service/v1). Import `service/v1/annotations.proto` to use them. The plugin reads them from kiln's API graph.

| Option | On | |
|---|---|---|
| `(service.v1.service) = {skip: true}` | service | Generate nothing for it. |
| `(service.v1.method) = {custom: true}` | method | Keep a standard-looking method custom. |
| `(service.v1.event) = {type, omit, scope}` | resource | Opt into the change feed; lifecycle events `<type>.created/updated/deleted`; `scope` names the pattern variable a webhook scope matches. Needs `update_time` and `etag`. |
| `(service.v1.state_event) = {type}` | state enum value | The event a record entering that state emits. |
| `(service.v1.error_domain) = {domain}` | enum | Its values are ErrorInfo reasons. |
| `(service.v1.error_reason) = {code, description, fix, detail, retryable, sentinel}` | enum value | One reason. |
| `(service.v1.adapter) = {role, fields}` | resource | A runtime-go store's record. |

Adapter roles and their conventional fields (rename with `fields`):

| Role | Fields (required in bold) |
|---|---|
| `ROLE_WEBHOOK` | **uri**, event_types, scope, paused (bool) or state (`*_PAUSED`), secret, previous_secret, rotate_time, create_time, delete_time |
| `ROLE_DELIVERY` | **event_id, event_type, subject, payload, state** (`*_PENDING/_SUCCEEDED/_FAILED`), **attempt_count, next_attempt_time, update_time, etag**, response_code, error_message, deliver_time, create_time |
| `ROLE_FEED_CURSOR` | **position** (Timestamp), **etag** |
| `ROLE_IDEMPOTENCY_KEY` | **method, request_id, state** (`*_IN_FLIGHT/_DONE`), **response**, create_time |

Extension numbers 53000-53006.
