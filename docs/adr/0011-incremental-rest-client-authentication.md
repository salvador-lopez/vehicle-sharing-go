# 0011. Incremental client authentication on the REST API

- Status: Accepted (not yet implemented)
- Date: 2026-12-14

## Context

Anyone can call `POST /cars`. mTLS and JWT prove different things: the calling
workload/channel versus the user and their permissions. A stolen bearer token can be
replayed from any client.

## Decision

Add client authentication in three steps, each following the library order of
[ADR 0004](0004-three-http-libraries-one-server-runner.md):
1. **mTLS** with a trust list of client-issuing CAs;
2. **JWT** bearer tokens from a local IdP (Keycloak) validated via JWKS;
3. **both**, with certificate-bound access tokens (RFC 8705) so a stolen token is
   useless without the client's private key.

## Consequences

- Each step can be learned and attacked separately.
- The final setup closes the token-replay gap.
