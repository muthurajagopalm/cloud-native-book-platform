# Cloud Native Book Platform

A production-oriented Go REST API deployed on an AWS EC2 instance using Docker Compose, with PostgreSQL, Redis, Prometheus, and Grafana.

The main objective of this project is to demonstrate backend development together with practical SRE concepts such as containerization, service health checks, monitoring, observability, failure detection, troubleshooting, and recovery.

---

## Architecture

```text
                         AWS EC2
                    Ubuntu Linux / t3.micro
                            |
                     Docker Compose
                            |
          +-----------------+------------------+
          |                 |                  |
          v                 v                  v
      Book API          PostgreSQL           Redis
       :8080                :5432             :6379
          |
          | /metrics
          v
     Prometheus
       :9090
          |
          | PromQL
          v
       Grafana
        :3000
```

### Request Flow

```text
Client
  |
  v
Book API
  |
  +----> PostgreSQL
  |
  +----> Redis
  |
  +----> /metrics
            |
            v
       Prometheus
            |
            v
         Grafana
```

---

# 1. Project Objectives

This project was developed to practice and demonstrate:

- Go REST API development
- PostgreSQL integration
- Redis integration
- Docker containerization
- Docker Compose
- Docker networking
- Container health checks
- Application metrics
- Prometheus monitoring
- PromQL
- Grafana dashboards
- AWS EC2 deployment
- Linux server administration
- Failure detection
- Service recovery
- Container troubleshooting
- Unit testing
- Git and GitHub deployment workflow

---

# 2. Technology Stack

| Component | Technology |
|---|---|
| Language | Go |
| HTTP Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Container Runtime | Docker |
| Orchestration | Docker Compose |
| Monitoring | Prometheus |
| Visualization | Grafana |
| Operating System | Ubuntu Linux |
| Cloud | AWS EC2 |
| Version Control | Git / GitHub |

---

# 3. Project Structure

```text
cloud-native-book-platform/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── cache/
│   │   └── redis.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── database/
│   │   └── postgres.go
│   │
│   ├── handler/
│   │   └── book_handler.go
│   │
│   ├── logger/
│   │   └── logger.go
│   │
│   ├── metrics/
│   │   └── metrics.go
│   │
│   ├── middleware/
│   │   └── request_logger.go
│   │
│   ├── model/
│   │   └── book.go
│   │
│   ├── repository/
│   │   └── book_repository.go
│   │
│   └── service/
│       ├── book_service.go
│       └── book_service_test.go
│
├── monitoring/
│   ├── grafana/
│   └── prometheus/
│       └── prometheus.yml
│
├── k8s/
│   ├── book-api-config.yaml
│   ├── book-api.yaml
│   ├── ingress.yaml
│   ├── namespace.yaml
│   ├── postgres.yaml
│   └── redis.yaml
│
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── .env
├── .gitignore
└── README.md
```

---

# 4. Application Architecture

The application follows a layered architecture:

```text
HTTP Request
     |
     v
  Handler
     |
     v
  Service
     |
     v
Repository
     |
     v
PostgreSQL
```

### Handler

Responsible for:

- Receiving HTTP requests
- Parsing request data
- Calling the service layer
- Returning HTTP responses

### Service

Responsible for:

- Business logic
- Input validation
- Coordinating repository operations

### Repository

Responsible for:

- Database operations
- Create
- Read
- Update
- Delete

### Model

Contains the Book entity used by the application and database layer.

---

# 5. Book API

## Health Check

```http
GET /health
```

Example:

```bash
curl http://localhost:8080/health
```

Expected:

```json
{
  "hostname": "container-hostname",
  "status": "UP"
}
```

The health endpoint is also used by the Docker health check.

---

## Get All Books

```http
GET /books
```

Example:

```bash
curl http://localhost:8080/books
```

---

## Create Book

```http
POST /books
```

Example:

```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title":"The Go Programming Language","author":"Alan Donovan"}'
```

---

## Get Book

```http
GET /books/:id
```

Example:

```bash
curl http://localhost:8080/books/1
```

---

## Update Book

```http
PUT /books/:id
```

Example:

```bash
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"The Go Programming Language - Updated","author":"Alan Donovan"}'
```

---

## Delete Book

```http
DELETE /books/:id
```

Example:

```bash
curl -X DELETE http://localhost:8080/books/1
```

---

# 6. PostgreSQL

PostgreSQL is used as the persistent database.

Container:

```text
book-postgres
```

Database:

```text
bookdb
```

A Docker named volume is used for persistent storage:

```text
postgres_data
```

### PostgreSQL Health Check

Docker uses:

```bash
pg_isready -U postgres -d bookdb
```

to determine whether PostgreSQL is ready.

---

# 7. Redis

Redis is used as the caching layer.

Container:

```text
book-redis
```

Port:

```text
6379
```

Redis is configured with AOF persistence:

```text
redis-server --appendonly yes
```

Redis health check:

```bash
docker exec book-redis redis-cli ping
```

Expected:

```text
PONG
```

---

# 8. Docker

The Book API is packaged as a Docker image using a multi-stage Dockerfile.

Container:

```text
book-api
```

Application port:

```text
8080
```

The final image contains the compiled Go application and a lightweight runtime environment.

---

# 9. Docker Compose

Docker Compose runs the complete application stack:

```text
book-api
book-postgres
book-redis
book-prometheus
book-grafana
```

Start the stack:

```bash
docker compose up -d
```

Check services:

```bash
docker compose ps
```

Expected:

```text
book-api          Up ... (healthy)
book-postgres     Up ... (healthy)
book-redis        Up ... (healthy)
book-prometheus   Up ...
book-grafana      Up ...
```

Stop the stack:

```bash
docker compose down
```

Start again:

```bash
docker compose up -d
```

---

# 10. Environment Configuration

Environment-specific configuration is stored in `.env`.

Example:

```env
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=bookdb

GRAFANA_ADMIN_USER=admin
GRAFANA_ADMIN_PASSWORD=admin
```

The `.env` file is excluded from Git using `.gitignore`.

```gitignore
.env
```

The credentials are therefore not committed to the Git repository.

> For a real production environment, a dedicated secret-management solution should be preferred over storing credentials in a plain `.env` file.

---

# 11. Docker Networking

All application containers communicate through the Docker bridge network:

```text
book-platform
```

Docker Compose provides internal DNS-based service discovery.

For example, the Book API connects to PostgreSQL using:

```text
DB_HOST=postgres
```

and Redis using:

```text
REDIS_HOST=redis
```

Prometheus scrapes the API using:

```text
book-api:8080
```

This demonstrates container-to-container communication using Docker's internal networking and service discovery.

---

# 12. Application Metrics

The Book API exposes Prometheus metrics through:

```http
GET /metrics
```

Example:

```bash
curl http://localhost:8080/metrics
```

Important application metrics include:

```text
book_api_http_requests_total
```

and:

```text
book_api_http_request_duration_seconds
```

---

# 13. HTTP Request Counter

The metric:

```text
book_api_http_requests_total
```

tracks the total number of HTTP requests received by the Book API.

Labels include:

```text
method
path
status
```

Example:

```text
book_api_http_requests_total{
    method="GET",
    path="/health",
    status="200"
} 29
```

This allows request traffic to be analyzed by endpoint and HTTP status.

---

# 14. HTTP Request Duration

The application also records request duration using:

```text
book_api_http_request_duration_seconds
```

This is a Prometheus histogram.

It can be used to analyze:

- Request latency
- Slow endpoints
- Latency distribution
- Percentile latency

---

# 15. Prometheus

Prometheus collects metrics from the Book API.

Prometheus:

```text
http://localhost:9090
```

Prometheus scrapes:

```text
book-api:8080/metrics
```

The scrape interval is:

```text
5 seconds
```

Configuration:

```text
monitoring/prometheus/prometheus.yml
```

---

# 16. Prometheus Health Check

Check Prometheus readiness:

```bash
curl http://localhost:9090/-/ready
```

Expected:

```text
Prometheus Server is Ready.
```

---

# 17. Prometheus Target Monitoring

Check Prometheus targets:

```bash
curl -s http://localhost:9090/api/v1/targets
```

The Book API target should show:

```text
job="book-api"
instance="book-api:8080"
health="up"
```

This verifies that Prometheus can:

1. Resolve the Docker service name
2. Connect to the Book API
3. Access `/metrics`
4. Successfully scrape application metrics

---

# 18. PromQL

Prometheus Query Language is used to query application metrics.

## Request Rate

```promql
sum(rate(book_api_http_requests_total[$__rate_interval]))
```

This calculates the average per-second request rate over Grafana's selected rate interval.

For a fixed one-minute interval:

```promql
sum(rate(book_api_http_requests_total[1m]))
```

---

## Requests by Endpoint

```promql
sum by (path) (
  rate(book_api_http_requests_total[$__rate_interval])
)
```

---

## Requests by HTTP Status

```promql
sum by (status) (
  rate(book_api_http_requests_total[$__rate_interval])
)
```

---

# 19. Availability Monitoring

Prometheus automatically provides the `up` metric for scrape targets.

Query:

```promql
up{job="book-api"}
```

Expected when the API is healthy:

```text
1
```

If Prometheus cannot scrape the API:

```text
0
```

Therefore:

```text
up = 1  -> Book API is reachable
up = 0  -> Book API is unavailable to Prometheus
```

---

# 20. Grafana

Grafana is used to visualize Prometheus metrics.

Grafana:

```text
http://localhost:3000
```

Check Grafana health:

```bash
curl -s http://localhost:3000/api/health
```

Expected:

```json
{
  "database": "ok"
}
```

Grafana uses Prometheus as its monitoring data source.

---

# 21. Monitoring Architecture

```text
                    Book API
                       |
                       | /metrics
                       v
                  Prometheus
                       |
                       | PromQL
                       v
                    Grafana
                       |
                       v
                Monitoring Dashboard
```

Prometheus handles metric collection and storage.

Grafana handles visualization and dashboards.

---

# 22. Failure Detection Test

A failure was intentionally simulated by stopping the Book API container.

Stop the API:

```bash
docker stop book-api
```

Verify that the API is unavailable:

```bash
curl http://localhost:8080/health
```

Expected:

```text
curl: (7) Failed to connect
```

Check Prometheus:

```bash
curl -s http://localhost:9090/api/v1/targets
```

The target should become:

```text
health="down"
```

PromQL:

```promql
up{job="book-api"}
```

should return:

```text
0
```

---

# 23. Service Recovery

Start the API again:

```bash
docker start book-api
```

Verify:

```bash
curl http://localhost:8080/health
```

Expected:

```json
{
  "status": "UP"
}
```

Wait for Prometheus to perform the next scrape, then check:

```bash
curl -s http://localhost:9090/api/v1/targets
```

The target should return:

```text
health="up"
```

PromQL:

```promql
up{job="book-api"}
```

should return:

```text
1
```

The failure/recovery flow is:

```text
Book API running
      |
      v
Prometheus UP
      |
      v
API failure
      |
      v
Prometheus DOWN
      |
      v
Troubleshooting
      |
      v
API recovery
      |
      v
Prometheus UP
```

---

# 24. Container Troubleshooting

List running containers:

```bash
docker ps
```

List all containers:

```bash
docker ps -a
```

Check application logs:

```bash
docker logs --tail 50 book-api
```

Follow logs:

```bash
docker logs -f book-api
```

Inspect the container:

```bash
docker inspect book-api
```

Check container health:

```bash
docker inspect book-api \
  --format '{{.State.Health.Status}}'
```

Check container resource usage:

```bash
docker stats
```

---

# 25. Container Exit Code Troubleshooting

During failure testing, the API container was intentionally terminated.

Inspect the container:

```bash
docker inspect book-api \
  --format 'Status={{.State.Status}} ExitCode={{.State.ExitCode}} RestartCount={{.RestartCount}} RestartPolicy={{.HostConfig.RestartPolicy.Name}}'
```

Docker events can also be inspected:

```bash
docker events --since 2m --until 0s --filter container=book-api
```

This is useful for determining:

- Container lifecycle events
- Exit codes
- Signals
- Restart behavior
- Container termination

---

# 26. PostgreSQL Troubleshooting

Check PostgreSQL:

```bash
docker ps --filter "name=book-postgres"
```

Check logs:

```bash
docker logs --tail 100 book-postgres
```

Check readiness:

```bash
docker exec book-postgres \
  pg_isready -U postgres -d bookdb
```

---

# 27. Redis Troubleshooting

Check Redis:

```bash
docker ps --filter "name=book-redis"
```

Check logs:

```bash
docker logs --tail 100 book-redis
```

Check Redis:

```bash
docker exec book-redis redis-cli ping
```

Expected:

```text
PONG
```

---

# 28. Prometheus Troubleshooting

Check Prometheus:

```bash
docker ps --filter "name=book-prometheus"
```

Check logs:

```bash
docker logs --tail 100 book-prometheus
```

Check readiness:

```bash
curl http://localhost:9090/-/ready
```

Check targets:

```bash
curl -s http://localhost:9090/api/v1/targets
```

Check application availability:

```promql
up{job="book-api"}
```

---

# 29. Grafana Troubleshooting

Check Grafana:

```bash
docker ps --filter "name=book-grafana"
```

Check logs:

```bash
docker logs --tail 100 book-grafana
```

Check health:

```bash
curl -s http://localhost:3000/api/health
```

---

# 30. AWS EC2 Deployment

The application is deployed on an Ubuntu AWS EC2 instance.

Deployment flow:

```text
Developer
    |
    | git push
    v
 GitHub
    |
    | git pull
    v
 AWS EC2
    |
    v
Docker Compose
    |
    +---- Book API
    +---- PostgreSQL
    +---- Redis
    +---- Prometheus
    +---- Grafana
```

---

# 31. Deployment Procedure

Connect to the EC2 instance using SSH.

Navigate to the project:

```bash
cd ~/cloud-native-book-platform
```

Check Git status:

```bash
git status
```

Pull the latest code:

```bash
git pull origin main
```

Validate Compose:

```bash
docker compose config --quiet
```

Start the stack:

```bash
docker compose up -d
```

Check services:

```bash
docker compose ps
```

---

# 32. Linux Resource Monitoring

The EC2 instance is resource-constrained, so Linux resource monitoring is important.

Check memory:

```bash
free -h
```

Check CPU:

```bash
nproc
```

Check disk:

```bash
df -h
```

Check system information:

```bash
uname -a
```

Check Docker resource consumption:

```bash
docker stats
```

Check Docker service:

```bash
sudo systemctl status docker --no-pager
```

---

# 33. Persistent Storage

Docker named volumes are used for persistent data:

```text
postgres_data
redis_data
prometheus_data
grafana_data
```

These provide persistent storage for:

- PostgreSQL
- Redis
- Prometheus
- Grafana

Avoid using:

```bash
docker compose down -v
```

unless the persistent data is intentionally being deleted.

---

# 34. Testing

Run all Go tests:

```bash
go test ./...
```

Run service tests:

```bash
go test ./internal/service -v
```

The project contains unit tests for the service layer.

---

# 35. Git Workflow

Check repository status:

```bash
git status
```

Pull latest changes:

```bash
git pull origin main
```

Stage a file:

```bash
git add <file>
```

Commit:

```bash
git commit -m "commit message"
```

Push:

```bash
git push origin main
```

The `.env` file is intentionally excluded from Git.

---

# 36. Operational Runbook

## API is unavailable

Check containers:

```bash
docker compose ps
```

Check API logs:

```bash
docker logs --tail 100 book-api
```

Check health:

```bash
curl http://localhost:8080/health
```

If necessary:

```bash
docker start book-api
```

Verify again:

```bash
curl http://localhost:8080/health
```

---

## Prometheus target is DOWN

Check:

```bash
curl -s http://localhost:9090/api/v1/targets
```

Look for:

```text
job="book-api"
health="down"
```

Then check:

```bash
curl http://localhost:8080/health
```

Check metrics:

```bash
curl http://localhost:8080/metrics
```

Check Docker network:

```bash
docker network ls
```

Inspect the application network:

```bash
docker network inspect cloud-native-book-platform_book-platform
```

---

## PostgreSQL is unavailable

Check:

```bash
docker compose ps
```

Check logs:

```bash
docker logs --tail 100 book-postgres
```

Check readiness:

```bash
docker exec book-postgres \
  pg_isready -U postgres -d bookdb
```

---

## Redis is unavailable

Check:

```bash
docker compose ps
```

Check logs:

```bash
docker logs --tail 100 book-redis
```

Check:

```bash
docker exec book-redis redis-cli ping
```

---

# 37. End-to-End Verification

After deployment, perform these checks:

### Containers

```bash
docker compose ps
```

### API

```bash
curl http://localhost:8080/health
```

### PostgreSQL

```bash
docker exec book-postgres \
  pg_isready -U postgres -d bookdb
```

### Redis

```bash
docker exec book-redis redis-cli ping
```

### Prometheus

```bash
curl http://localhost:9090/-/ready
```

### Prometheus targets

```bash
curl -s http://localhost:9090/api/v1/targets
```

### Grafana

```bash
curl -s http://localhost:3000/api/health
```

### Application metrics

```bash
curl -s http://localhost:8080/metrics | grep book_api
```

### Application availability

```promql
up{job="book-api"}
```

Expected:

```text
1
```

---

# 38. SRE Concepts Demonstrated

This project demonstrates practical SRE concepts including:

### Observability

The application exposes metrics through:

```text
/metrics
```

### Availability

Prometheus `up` metric provides an availability signal:

```text
1 = reachable
0 = unreachable
```

### Health Checks

Docker health checks verify:

- Book API
- PostgreSQL
- Redis

### Monitoring

Prometheus continuously scrapes:

```text
book-api:8080/metrics
```

### Troubleshooting

The project demonstrates:

```text
Symptom
   |
   v
Check service
   |
   v
Check container
   |
   v
Check logs
   |
   v
Check health
   |
   v
Check dependencies
   |
   v
Check Prometheus
   |
   v
Recover service
   |
   v
Verify recovery
```

### Failure Recovery

The Book API was intentionally stopped and recovered.

Prometheus transitioned from:

```text
UP -> DOWN
```

and after recovery:

```text
DOWN -> UP
```

---

# 39. Lessons Learned

This project provided practical experience with:

- Go REST APIs
- PostgreSQL
- Redis
- Linux
- AWS EC2
- SSH
- Docker
- Docker Compose
- Docker networking
- Service discovery
- Health checks
- Prometheus
- PromQL
- Grafana
- Application metrics
- Container troubleshooting
- Failure simulation
- Service recovery
- Unit testing
- Git/GitHub
- Production-oriented deployment practices

---

# 40. Future Improvements

Potential future improvements include:

- HTTPS/TLS
- Domain name
- Reverse proxy
- Centralized logging
- Loki
- Alertmanager
- Grafana alert rules
- CI/CD pipeline
- Container image registry
- Secret management
- Automated deployments
- Kubernetes deployment
- Horizontal scaling
- Load balancing
- Distributed tracing
- Infrastructure as Code
- AWS managed services

These are future improvements and are not part of the current Docker Compose deployment.

---

# 41. Final Architecture

```text
                         AWS EC2
                            |
                     Docker Compose
                            |
        +-------------------+-------------------+
        |                   |                   |
        v                   v                   v
    Book API            PostgreSQL            Redis
     :8080                :5432               :6379
        |
        | /metrics
        v
   Prometheus
      :9090
        |
        | PromQL
        v
     Grafana
      :3000
```

---

# 42. Project Status

The current project has completed:

- [x] Go REST API
- [x] CRUD operations
- [x] PostgreSQL integration
- [x] Redis integration
- [x] Docker containerization
- [x] Docker Compose deployment
- [x] Docker networking
- [x] Health checks
- [x] Application metrics
- [x] Prometheus monitoring
- [x] PromQL queries
- [x] Grafana monitoring
- [x] AWS EC2 deployment
- [x] Unit testing
- [x] Failure simulation
- [x] Failure detection
- [x] Service recovery
- [x] Container troubleshooting
- [x] Git/GitHub deployment workflow
- [x] Persistent Docker volumes
- [x] Operational runbook
- [x] SRE-oriented documentation

The project is designed as a practical cloud-native and SRE demonstration project.
