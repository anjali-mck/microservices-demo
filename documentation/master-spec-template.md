# Master Spec Integration Pattern Templates

Templates used by `/sp.sync-master-spec` to generate capability documentation in `master-spec.md`.

---

## APIs (REST Endpoints)

```markdown
### X.Y {User Story Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Endpoint**: `{METHOD} /api/vX/{path}`
- **Method**: {Idempotent/Non-idempotent}, {Safe/Unsafe}
- **Path Parameters**: {param (type) — description} OR None
- **Query Parameters**: {param (type) — description} OR None
- **Request Body**: `{DtoName}` — {key fields} OR None
- **Response**: `{ResponseDtoName}` — {key fields}
- **Validation**: {Bean/Custom/Database validation rules} OR None
- **Transaction**: {@Transactional scope} OR None
- **Query Logic**: {Key WHERE/ORDER BY clauses} OR N/A
- **Performance SLO**: P95 < {X}ms for {scenario}
- **Error Codes**:
  - 400 Bad Request — {when}
  - 404 Not Found — {when}
  - 409 Conflict — {when}
  - 500 Internal Server Error — {when}
```

---

## Asynchronous Messaging (Event-Driven)

```markdown
### X.Y {Event/Message Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Pattern**: {Publish/Subscribe/Request-Reply}
- **Broker**: {Kafka/RabbitMQ/SQS}
- **Topic/Queue**: `{topic-or-queue-name}`
- **Message Schema**: `{DtoName}` — {key fields}
- **Serialization**: {JSON/Avro/Protobuf}
- **Ordering**: {Partition key strategy} OR Unordered
- **Retry Policy**: {Max retries, backoff strategy}
- **DLQ**: {Dead-letter queue name and handling}
- **Idempotency**: {Deduplication strategy}
- **Performance SLO**: P95 processing < {X}ms
```

---

## Real-Time Communication (WebSockets/SSE)

```markdown
### X.Y {Real-Time Feature Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Protocol**: {WebSocket/SSE}
- **Endpoint**: `{ws://path or GET /path}`
- **Events**: {List of event types emitted/received}
- **Authentication**: {JWT/Session/API Key}
- **Reconnection**: {Strategy and backoff}
- **Heartbeat**: {Interval}
- **Max Connections**: {Per client/total}
- **Performance SLO**: Message delivery < {X}ms
```

---

## Webhooks (Outbound Notifications)

```markdown
### X.Y {Webhook Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Trigger**: {What event triggers the webhook}
- **Method**: `POST`
- **Target URL**: {Configured via env/DB}
- **Payload**: `{DtoName}` — {key fields}
- **Authentication**: {HMAC signature/Bearer token/None}
- **Retry Policy**: {Max retries, backoff, timeout}
- **Failure Handling**: {DLQ/Alert/Log}
- **Performance SLO**: Delivery attempt < {X}ms after trigger
```

---

## Data Exports and Batch Operations

```markdown
### X.Y {Batch Operation Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Type**: {Scheduled Job/On-Demand Export/Bulk Import}
- **Schedule**: {Cron expression} OR On-demand
- **Input**: {Source table/file/API}
- **Output**: {Target table/file/API}
- **Format**: {CSV/JSON/Parquet}
- **Batch Size**: {Records per batch}
- **Failure Handling**: {Skip/Retry/Abort}
- **Performance SLO**: {X} records per {Y} minutes
```

---

## Database Access (Direct/Shared)

```markdown
### X.Y {Database Feature Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Database**: PostgreSQL {version}
- **Schema**: `{schema_name}`
- **Tables**:
  - `{table_name}` — {key columns and purpose}
- **Constraints**:
  - `{constraint_name}` — {type} on {columns}
- **Indexes**:
  - `{index_name}` — on ({columns}) — {purpose}
- **Access Pattern**: {Read-heavy/Write-heavy/Mixed}
- **Migrations**: `{migration_file_name}`
```

---

## Health and Observability Endpoints

```markdown
### X.Y {Observability Feature Title}

**User Story**: As a {user type}, I want to {action} so that {benefit}.

**JIRA**: {TICKET-ID}

**Business Requirements**:
- {System does X for Y reason (business justification)}
- ...

**Implementation Details**:
- **Endpoint**: `GET /{path}` OR None
- **Framework**: {NestJS Logger/Prometheus/Custom}
- **Log Levels**:
  - `log` — {what is logged at this level}
  - `warn` — {what is logged at this level}
  - `error` — {what is logged at this level}
- **Metrics**: {What is being tracked}
- **Format**: {JSON structured/Plain text}
- **PII Masking**: {What fields are masked and how}
- **Correlation ID**: {Field used for request tracing}
```
