# 🧩 go-base-mongodb

A minimal, production-ready Go + MongoDB boilerplate designed for clean architecture, easy testing, and rapid prototyping.  
This repository provides a solid foundation for building RESTful APIs or backend services with Go and MongoDB, including Makefile utilities for build, test, and container orchestration.

---

## 🚀 Getting Started

Follow these steps to set up and run the project locally for development and testing purposes.

### 1️⃣ Clone the repository
```bash
git clone https://github.com/muhammetburakgolec/go-base-mongodb.git
cd go-base-mongodb
```

### 2️⃣ Initialize the repository (if starting from scratch)
```bash
git init
git commit --allow-empty -m "init: empty base commit"
git add .
git commit -m "feat: add initial Go + MongoDB project structure"
```

### 3️⃣ Build & Run the project
Use the provided Makefile to automate common tasks:

| Command | Description |
|----------|-------------|
| `make all` | Build project and run tests |
| `make build` | Build the Go binary |
| `make run` | Run the application |
| `make docker-run` | Create and start MongoDB container |
| `make docker-down` | Stop and remove MongoDB container |
| `make itest` | Run integration tests with MongoDB |
| `make watch` | Live reload the application |
| `make test` | Run unit tests |
| `make clean` | Clean up build artifacts |

---

## 🧰 Prerequisites

Before running the project, make sure you have installed:
- [Go 1.25.1+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- [Make](https://www.gnu.org/software/make/)
- [MongoDB CLI Tools](https://www.mongodb.com/try/download/database-tools) (optional)

---

## ⚙️ Environment Setup

Create an `.env` file in the project root with the following example variables:

```bash
MONGO_URI=mongodb://localhost:27017
MONGO_DB=go_base_db
PORT=8080
```

You can adjust these for your environment or Docker configuration.

---

## 🧠 Notes

- This base project follows a modular directory structure for scalability.
- It uses idiomatic Go practices and minimal dependencies.
- Perfect as a starting point for building internal APIs, microservices, or proof-of-concept systems.

---

## 📝 License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
