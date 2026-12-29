# Tour booking app

Microservices app for booking tours. Team project from university, team of 4 (Damjan Petrov, Ana Marković, Aleksandra Rudež, Dragan Polić).

## What I worked on

- **API gateway** (Go, Gin): routing, JWT check, gRPC client for the tour service and the saga for publishing a tour
- **Follower service** (Go, Neo4j): the first version, with follow, unfollow and follower lists
- **Tour service** (Java, Spring Boot): gRPC server, transport times, part of the validation
- Comments and blog creation, and a part of the Angular frontend

## Services

| Service | Stack |
|---|---|
| gateway | Go, Gin, gRPC |
| stakeholders-service | Go, PostgreSQL |
| follower-service | Go, Neo4j |
| blog-service | TypeScript, MongoDB |
| tour-service | Java, Spring Boot, PostgreSQL |
| frontend | Angular |

Logs, metrics and traces go to Grafana (Loki, Prometheus, Tempo), see `monitoring/`.

## Run it

Copy `.env.example` to `.env` in `blog-service`, `follower-service`, `gateway` and `stakeholders-service`. Use the same `JWT_SECRET` in all of them. Then:

```bash
docker compose up --build
```

The gateway is on http://localhost:8080.

The passwords in this repo are only for running it locally.
