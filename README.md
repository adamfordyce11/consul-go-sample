# Consul & Go Sample with Docker Compose

![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![Docker Compose](https://img.shields.io/badge/Docker%20Compose-1D63ED?style=for-the-badge&logo=docker&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)


This sample project demonstrates how to:
1. Spin up a local HashiCop Consul instance using Docker Compose.
2. Register test services in Consul.
3. Query Consul using a Golang SDK microservice running in a container. 
4. Test integrations quickly without deploying a full Kubernetes cluster.

> Perfect for quick SDK testing, learning Consul API usage, and portable demos.

--- 

## Project Structure

```bash
.
├── compose.yaml        # Docker Compose stack for Consul + Go app
├── Dockerfile          # Multi-stage build for Go microservice
├── src/
│   ├── main.go         # Example Go program using Consul API
│   ├── go.mod
│   └── go.sum
├── README.md           # This file
└── docs/diagram.png    # Architecture diagram
```

---

## Architecture 

* Consul container: Single instance with persistent storage
* Go Ccontainer: Connects to Consul using `CONSUL_HTTP_ADDR`
* Docker Compose: Orchestrates the stack

---

## Prerequisites

* Docker
* Docker Compose
* Go 1.24+ if running outside of the Docker container

--- 

## Quick Start

1. Clone the repository 

```bash
git clone https://github.com/adamfordyce11/consul-go-sample.git
cd consul-go-sample
```

2. Start Consul Only

```bash
docker-compose up -d consul
```

> Access the web UI at: http://localhost:8500

---

3. Register Test Services

```bash
export CONSUL_HTTP_ADDR=http://127.0.0.1:8500

consul services register -name bbc -address bbc.co.uk
consul services register -name google -address google.com
consul services register -name linkedin -address linkedin.com
```

Verify

```bash
curl -s $CONSUL_HTTP_ADDR/v1/catalog/services | jq

```

---

4. Build and run the Go microservice

```bash
docker-compose up --build
```
Expected output in the logs:

```bash
hello, lets connect to Consul at 'http://consul:8500'
there are 4 services registered in Consul
 - google @ google.com
 - linkedin @ linkedin.com
 - bbc @ bbc.co.uk
 - consul @

```

---

## Code Highlights

* Uses HashiCorp Consul API SDK
* Periodically queries Consul catalog and prints registered services.
* Lightweight multi-stage Docker build for a minimal runtime image.

Example loop from `main.go`:

```go
services, _, err := client.Catalog().Services(nil)
if err != nil {
  panic(err)
}
for svc := range services {
  thisSvc, _, _ := client.Catalog().Service(svc, "", nil)
  fmt.Printf(" - %s @ %s\n", svc, thisScv[0].ServiceAddress)
}
```

---

## Cleanup 

To stop and remove the stack: 

```bash
docker-compose down -v
```

--- 

## Next Steps 

* Try and register the servces programatically - adding health checks
* Extend to monitor the service healthchecks
* Port to a Kubernetes deployment


