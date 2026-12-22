# 0010. Migrate Kafka to KRaft before securing it

- Status: Accepted (not yet implemented)
- Date: 2026-12-14

## Context

The dev broker runs Confluent Platform 7.4.3 with ZooKeeper. ZooKeeper is removed in
Kafka 4.0 and securing it adds its own TLS, SASL and ACL configuration.

## Decision

Before Phase 5 (Kafka transport security), migrate the dev broker to **KRaft**
(combined broker + controller) and remove ZooKeeper. ZooKeeper TLS is covered only in
theory.

## Consequences

- Fewer components and configuration domains to secure.
- Requires resetting the broker data volume and re-checking relay, consumer and tests.
