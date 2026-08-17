# Desafío técnico — Factorización QR + Estadísticas

Dos APIs desacopladas que se comunican por HTTP, protegidas con JWT, más un frontend en React que las consume.

```
┌──────────────┐  matriz   ┌──────────────────┐   Q, R    ┌───────────────────┐
│   Frontend   │ ────────► │   go-api (Go)    │ ────────► │  node-api (Nest)  │
│  React+Vite  │           │  Fiber + JWT     │           │  Express (Nest)   │
│              │ ◄──────── │  Householder QR  │ ◄──────── │  estadísticas     │
└──────────────┘  Q,R+stats└──────────────────┘  stats    └───────────────────┘
```

1. El frontend pide un token (`POST /api/v1/auth/token`) y envía la matriz a la API Go.
2. 'go-api' calcula la factorización QR (reflexiones de Householder) y reenvía 'Q' y 'R' a 'node-api', propagando el mismo `Authorization: Bearer`.
3. 'node-api' calcula máximo, mínimo, promedio, suma total y verifica si alguna matriz (Q o R) es diagonal.
4. 'go-api' agrega la respuesta de estadísticas y devuelve `{ q, r, statistics }` al frontend.

# Estructura

```
go-api/       API en Go (Fiber) — factorización QR, emisión y verificación de JWT, cliente HTTP hacia node-api
node-api/     API en NestJS (TypeScript) — cálculo de estadísticas, verificación de JWT
frontend/     SPA en React (Vite) — login, editor de matriz, visualización de resultados
docker-compose.yml
```

# Cómo correrlo

```bash
cp .env.example .env   # opcional, valores por defecto ya funcionan
docker compose up --build
```

- Frontend: http://localhost:8081
- API Go: http://localhost:8080 (credenciales demo: `demo-client` / `demo-secret`)
- API Node: http://localhost:3000 (normalmente no se llama directo; la orquesta go-api)

Verificado de punta a punta: `docker compose build` levanta las 3 imágenes, `docker compose up` las conecta, y un flujo real (login → QR → estadísticas) fue probado contra los contenedores antes de entregar esto.

# Tests

```bash
# Go
cd go-api && go test ./...

# Node
cd node-api && npm install && npm test && npm run test:e2e

# Frontend (build de producción)
cd frontend && npm install && npm run build
```

# Endpoints

- go-api

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| POST | `/api/v1/auth/token` | — | `{ clientId, clientSecret }` → `{ token }` |
| POST | `/api/v1/qr` | Bearer JWT | `{ matrix: number[][] }` → `{ q, r, statistics }` |

- node-api

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| POST | `/api/v1/statistics` | Bearer JWT | `{ matrices: { [nombre]: number[][] } }` → `{ max, min, average, sum, diagonal, anyDiagonal }` |



