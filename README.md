# Volindo Test

Microservices demo: orders, payment, inventory with gRPC, Temporal, and PostgreSQL.

## Run

```bash
make up      # build and start all services
make down    # stop all services
```

Services after startup:

| Service        | Address               |
|----------------|-----------------------|
| orders gRPC    | `localhost:9090`      |
| payment gRPC   | `localhost:9091`      |
| inventory gRPC | `localhost:9092`      |
| Temporal UI    | http://localhost:8080 |

### Load test (requires [ghz](https://ghz.sh))

```bash
make load-test                          # 1000 RPS, 60s
make load-test RPS=500 DURATION=30s     # custom rate/duration
```

Results are saved to `load-test-report.html`.
