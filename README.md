# FluxSim

FluxSim is an **open-source, Kafka-first synthetic data ingestion simulator**.

It helps teams test Kafka-based ingestion systems with:

- configurable event rates
- schema-aware data generation
- deterministic, repeatable simulations
- realistic field-level generators

FluxSim runs entirely inside your infrastructure and is designed for
pre-production, staging, and performance testing environments.

---

## Features (current)

- Kafka-first event simulation
- Fixed-rate load generation (events/sec)
- Graceful shutdown & safe lifecycle
- JSON Schema validation
- Configurable field generators:
  - UUIDs
  - enums with weights
  - timestamps (time windows)
  - booleans
- Deterministic runs via seed
- CLI-driven (`fluxsim run`)

---

## Quick Start

### 1. Build

```bash
go build -o fluxsim ./cmd/fluxsim
```

### 2. Run a dry simulation

```bash
./fluxsim run --config sim.yaml --dry-run
```

### 3. Run with Kafka

```bash
./fluxsim run --config sim.yaml
```

### Example Config

```bash
run:
  seed: 42
  ratePerSecond: 1000
  durationSeconds: 60

kafka:
  bootstrapServers: "localhost:9092"
  topic: "tickets.v1"

schema:
  file: ticket.schema.json

fields:
  id:
    generator: string.uuid
  priority:
    generator: string.enum
    values: ["P1", "P2", "P3"]
    weights: [5, 20, 75]
```

## Status

🚧 FluxSim is under active development.
Expect breaking changes until v0.1.0.
