# Dependency Dashboard

A simple dashboard for tracking project dependencies and their OpenSSF Scorecard metrics.

## Project Structure
- `/server` — Go-based Backend.
- `/client` — React (Vite) Frontend.


## Getting Started


### 1. Build and Run
To build the images and start all services (Frontend & Backend) in the background:
```bash
docker compose up --build
```

---

## Run locally

### 1. Start the Server (Backend)
```bash
cd server
go run ./cmd -config ./etc/config.yaml
```

### 2. Start the Client (Web)
```bash
cd client
npm install
npm run dev
```

---

## Entry points

### Backend (Go)
- **Entry Point**: `./server/cmd/main.go`
  Main execution file that initializes the server and configuration.
- **Request Handlers**: `./server/rest/handlers/`
  Contains the logic for processing API requests.
- **API Specification**: `./server/rest/api.yaml`
  OpenAPI (Swagger) definition of all endpoints.
  
 _Database operations run directly without transaction wrapping for simplicity_

### Frontend (React)
- **Web Entry Point**: `./client/src/main.jsx`
  Main React entry point for DOM mounting and provider initialization.



