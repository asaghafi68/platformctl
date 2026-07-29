# PlatformCTL

> A lightweight Kubernetes CLI written in Go using `client-go`.

PlatformCTL is an open-source command-line tool built for learning, experimenting, and managing Kubernetes clusters through the official Kubernetes Go client (`client-go`).

The project is designed as a long-term educational and portfolio project focused on Go, Kubernetes, and Platform Engineering best practices.

---

## Project Status

🚧 **Under Active Development**

Current Version:

```
v0.1.0
```

Completed:

* ✅ Go project initialization
* ✅ Go Modules
* ✅ Kubernetes client-go integration
* ✅ Connect to Kubernetes cluster
* ✅ Cluster information command

Next Milestone:

* Project Architecture
* Version command
* Logging
* Cobra CLI

---

## Goals

The main goals of this project are:

* Learn Go by building a real application.
* Understand the Kubernetes API.
* Work directly with `client-go`.
* Build a production-style CLI application.
* Follow clean architecture and Go best practices.
* Create a portfolio-quality Platform Engineering project.

---

## Planned Features

### Cluster

* Cluster Information
* Kubernetes Version
* API Server Information

### Nodes

* List Nodes
* Describe Nodes
* Labels
* Taints

### Namespaces

* List
* Create
* Delete

### Pods

* List
* Describe
* Logs
* Exec
* Delete

### Deployments

* List
* Scale
* Restart
* Rollout Status

### Services

* List
* Describe

### ConfigMaps

* Create
* Update
* Delete

### Secrets

* List
* Create

### Diagnostics

* Health Check
* Events
* Metrics

---

## Technology Stack

* Go
* Kubernetes
* client-go
* Git
* GitHub
* GitHub Actions
* Docker
* VS Code

---

## Project Structure

```
platformctl/

├── cmd/
├── internal/
├── pkg/
├── docs/
├── go.mod
├── go.sum
└── main.go
```

> The project structure will evolve as new features are implemented.

---

## Requirements

* Go 1.24+
* Kubernetes Cluster
* kubeconfig file
* Git

---

## Build

```bash
go build .
```

---

## Run

```bash
./platformctl cluster-info
```

Example output:

```
Kubernetes Cluster Information
--------------------------------
Nodes: 2
- k8s-cp01
- k8s-worker01
```

---

## Development Roadmap

The complete roadmap is maintained in:

```
docs/ROADMAP.md
```

---

## Documentation

Future documentation will include:

* Architecture
* Design Decisions
* Development Guide
* Release Process
* Contributing Guide

---

## License

MIT License

---

## Author

**Ali Saghafi**

Platform Engineering & DevOps Learning Project

GitHub:

https://github.com/asaghafi68/platformctl
