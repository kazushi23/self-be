# Event Scheduler Application - Production Architecture

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                     NGINX Load Balancer                      │
│                    (SSL/TLS Termination)                     │
└──────────────────────┬──────────────────────────────────────┘
                       │
        ┌──────────────┼──────────────┐
        │              │              │
        ▼              ▼              ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│   Go API     │ │   Go API     │ │   Go API     │
│  Instance 1  │ │  Instance 2  │ │  Instance 3  │
└──────┬───────┘ └──────┬───────┘ └──────┬───────┘
       │                │                │
       └────────────────┼────────────────┘
                        │
        ┌───────────────┼───────────────┐
        │               │               │
        ▼               ▼               ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│   Redis      │ │  PostgreSQL  │ │   RabbitMQ   │
│   Cluster    │ │   Primary    │ │   Cluster    │
└──────────────┘ │   + Replica  │ └──────────────┘
                 └──────────────┘
                        │
        ┌───────────────┼───────────────┐
        │               │               │
        ▼               ▼               ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│    Kafka     │ │     MQTT     │ │   Firebase   │
│   Cluster    │ │    Broker    │ │     FCM      │
└──────────────┘ └──────────────┘ └──────────────┘
```

## Component Purposes

### 1. **NGINX Load Balancer**
- Distributes traffic across Go API instances
- SSL/TLS termination
- Health checks and failover
- Rate limiting at network level

### 2. **Redis**
- Session management
- API rate limiting counters
- Caching layer
- Real-time event tracking

### 3. **API Rate Limiter**
- Token bucket algorithm
- Per-user and per-IP limits
- Distributed rate limiting via Redis

### 4. **Firebase Push Notifications**
- Mobile push notifications
- Event reminders
- Real-time alerts

### 5. **Kafka**
- Event streaming
- Audit logs
- Analytics pipeline
- Event sourcing

### 6. **RabbitMQ**
- Task queuing
- Email notifications
- Background job processing
- Reliable message delivery

### 7. **MQTT**
- Real-time event updates
- IoT device integration
- Lightweight pub/sub for mobile clients

### 8. **Zero Trust Architecture**
- JWT-based authentication
- mTLS between services
- Service mesh (Istio-ready)
- No implicit trust

### 9. **IAM (Identity & Access Management)**
- RBAC (Role-Based Access Control)
- OAuth2/OIDC integration
- Fine-grained permissions
- User/Service authentication

### 10. **Failover**
- PostgreSQL primary-replica setup
- Redis Sentinel for HA
- RabbitMQ clustering
- Health checks and circuit breakers

## Project Structure

```
event-scheduler/
├── backend/
│   ├── cmd/
│   │   ├── api/              # API server
│   │   ├── worker/           # Background workers
│   │   └── migrate/          # Database migrations
│   ├── internal/
│   │   ├── auth/             # Authentication & IAM
│   │   ├── config/           # Configuration
│   │   ├── db/               # Database layer
│   │   ├── handlers/         # HTTP handlers
│   │   ├── middleware/       # Middleware (rate limit, auth)
│   │   ├── models/           # Data models
│   │   ├── services/         # Business logic
│   │   │   ├── event/
│   │   │   ├── notification/
│   │   │   └── messaging/
│   │   └── pkg/
│   │       ├── kafka/
│   │       ├── mqtt/
│   │       ├── rabbitmq/
│   │       ├── redis/
│   │       └── firebase/
│   ├── migrations/           # SQL migrations
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── views/
│   │   ├── services/
│   │   ├── store/
│   │   └── router/
│   ├── package.json
│   └── vite.config.js
├── docker/
│   ├── api.Dockerfile
│   ├── worker.Dockerfile
│   ├── frontend.Dockerfile
│   └── nginx.Dockerfile
├── deploy/
│   ├── docker-compose.yml
│   ├── docker-compose.prod.yml
│   ├── kubernetes/           # K8s manifests
│   └── nginx/
│       └── nginx.conf
└── README.md
```

## Tech Stack

**Backend:**
- Go 1.21+
- PostgreSQL 15
- Redis 7
- RabbitMQ 3.12
- Kafka 3.5
- MQTT (Mosquitto)

**Frontend:**
- Vue 3 (Composition API)
- TypeScript
- Pinia (State Management)
- Vite
- Tailwind CSS

**Infrastructure:**
- Docker & Docker Compose
- NGINX
- Firebase Admin SDK
- Prometheus + Grafana (monitoring)

| Scenario                                             | Use             |
| ---------------------------------------------------- | --------------- |
| IoT / car diagnostics / mobile telemetry             | 🟢 **MQTT**     |
| Task queue (email sending, file processing)          | 🟢 **RabbitMQ** |
| Event stream processing / analytics                  | 🟢 **Kafka**    |
| Microservice → microservice with guaranteed delivery | 🟢 **RabbitMQ** |
| Logging billions of events per day                   | 🟢 **Kafka**    |
| Sending updates to thousands of devices              | 🟢 **MQTT**     |


| Function              | Uses         | Purpose                                                                 | Message Type                 | Receiver                                             |
| --------------------- | ------------ | ----------------------------------------------------------------------- | ---------------------------- | ---------------------------------------------------- |
| `publishKafkaEvent()` | **Kafka**    | Send structured, persistent event for analytics or downstream consumers | Event stream                 | Analytics systems, data lake, microservices          |
| `queueRabbitTask()`   | **RabbitMQ** | Send **work/task** for a background worker to execute                   | Job/task queue               | Worker service (e.g., send email, push notification) |
| `publishMQTTUpdate()` | **MQTT**     | Send **real-time live updates** to user devices                         | Live feed / realtime message | User’s phone/browser/device                          |
