# Architecture Decision Records

Short records of significant decisions: why they were taken and what they imply.
Format: Status, Context, Decision, Consequences ([ADR 0001](0001-record-architecture-decisions.md)).

| # | Decision | Status |
|---|----------|--------|
| 0001 | [Record architecture decisions](0001-record-architecture-decisions.md) | Accepted |
| 0002 | [Test layout per bounded context](0002-test-layout-per-bounded-context.md) | Accepted |
| 0003 | [Cobra for every executable](0003-cobra-for-every-executable.md) | Accepted |
| 0004 | [Three HTTP libraries, one server runner](0004-three-http-libraries-one-server-runner.md) | Accepted |
| 0005 | [HTTPS with TLS 1.3 minimum and no plain HTTP fallback](0005-https-tls13-and-fail-fast.md) | Accepted |
| 0006 | [Certificate hot reload on SIGHUP](0006-certificate-hot-reload-on-sighup.md) | Accepted |
| 0007 | [HSTS over TLS with a short default max-age](0007-hsts-over-tls.md) | Accepted |
| 0008 | [step-ca as the private CA](0008-step-ca-as-private-ca.md) | Accepted |
| 0009 | [Public CA issuance is theoretical only](0009-public-ca-theoretical-only.md) | Accepted |
| 0010 | [Migrate Kafka to KRaft before securing it](0010-kafka-kraft-before-tls.md) | Accepted (not yet implemented) |
| 0011 | [Incremental client authentication on the REST API](0011-incremental-rest-client-authentication.md) | Accepted (not yet implemented) |
| 0012 | [JOSE as the default message envelope, CMS as a learning variant](0012-jose-default-cms-learning-variant.md) | Accepted (not yet implemented) |
| 0013 | [Mermaid for diagrams](0013-mermaid-for-diagrams.md) | Accepted |
| 0014 | [Hand-written JSON Schemas for REST response contracts](0014-json-schema-rest-contracts.md) | Accepted |
| 0015 | [Clients trust either the system roots or the private root, never both](0015-private-root-replaces-system-roots.md) | Accepted |
| 0016 | [Certificate sources share one file contract and are selected with CERTS_SOURCE](0016-certificate-sources-share-one-file-contract.md) | Accepted |
| 0017 | [Versioning: public API and one release per security phase](0017-versioning-public-api-and-release-per-phase.md) | Accepted |
| 0018 | [Mutation testing: a manual check per case and a Gremlins sweep per package](0018-mutation-testing-manual-per-case-gremlins-sweep.md) | Accepted |
