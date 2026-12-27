# Event pipeline

Domain events leave the inventory context through a **transactional outbox** relayed
from the **MySQL binlog** to **Kafka**.

```mermaid
sequenceDiagram
    autonumber
    participant API as rest-api<br/>CreateCarHandler
    participant DB as MySQL
    participant Relay as message-relay
    participant Redis
    participant Kafka as Kafka<br/>inventory-vehicles-car
    participant Consumer as domain-event-consumer<br/>CarProjector

    API->>DB: BEGIN, INSERT car, INSERT outbox row, COMMIT
    DB-->>Relay: binlog row event (INSERT on outbox)
    Relay->>Kafka: produce (key = aggregate id, topic by aggregate type)
    Relay->>Redis: store last binlog position
    Kafka-->>Consumer: CarCreated
    Consumer->>DB: INSERT car projection
    Note over Relay,Redis: on restart, the relay resumes from the stored position
```

## 1. Writing events (rest-api)

- `CreateCarHandler` stores the car and publishes the events recorded by the aggregate
  inside **one database transaction**, so the car and its events are committed together.
- `pkg/domain/event.AgRootEventPublisher` hands the events to
  `pkg/database/gorm.OutboxRepository`, which inserts one row per event into the
  `outbox` table (`pkg/database/gorm/model.OutboxRecord`): aggregate type and id, event
  type, JSON payload, and optional Kafka header keys/values.

## 2. Relaying events (message-relay)

`inventory-message-relay run`, configured by
`app/inventory/cmd/vehicle/message-relay/cmd/message-relay.yaml` (copied from
`message-relay.yaml.dist`):

- `pkg/message-relay/source/binlog/mysql` tails the binlog with
  [go-mysql](https://github.com/go-mysql-org/go-mysql) `canal`, filtered on the outbox
  table.
- `relay.EventMapper` accepts only `INSERT` row events and extracts aggregate id, type
  and payload.
- `dispatcher/kafka` produces with [sarama](https://github.com/IBM/sarama) (imported as `github.com/Shopify/sarama`)
  (`RequiredAcks = WaitForAll`): the topic is chosen by matching the aggregate type
  against `aggregateTypeRegexp`, the message key is the aggregate id (ordering per
  aggregate), and columns can be mapped to Kafka headers.
- Every binlog position synced by canal (`OnPosSynced`) is stored in **Redis**
  (`pkg/message-relay/source/binlog/redis`), so a restart resumes where it stopped.

## 3. Consuming events (domain-event-consumer)

`inventory-domain-event-consumer start`, configured by
`app/inventory/cmd/vehicle/domain-event-consumer/cmd/consumer.yaml` (copied from
`consumer.yaml.dist`):

- Consumes `inventory-vehicles-car` with
  [confluent-kafka-go](https://github.com/confluentinc/confluent-kafka-go) (librdkafka,
  CGO), group `inventory-vehicles`.
- `projection.CarProjector` decodes the VIN (currently a fake decoder) and stores the
  car projection that the rest-api `GET /cars/{id}` reads.

## Security status

Every hop of the pipeline is still plaintext and unauthenticated. The plan to secure
it (Kafka TLS/mTLS and ACLs, event signing, envelope encryption, data stores over TLS) is
in the [security learning plan](../security/plan.md).
