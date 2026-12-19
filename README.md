# ScanKart — QR-Based Shopping & Billing

A simple, functional QR-based shopping and billing application built with **Go (Echo)**, **SQLite**, and **React + TypeScript + Vite + Tailwind CSS**.

## Features

- **Username & Password Authentication**: Sign up and sign in using `bcrypt`-hashed passwords and HMAC-SHA256 signed `HttpOnly` session cookies (`scankart_session`).
- **QR Code Scanning**: Scan product QR codes (containing only the product SKU) using the device camera (`html5-qrcode`) with a 2.5s duplicate-scan cooldown and manual SKU lookup fallback.
- **Product Lookup**: Fetches live product details, stock availability, and unit price from SQLite.
- **Server-Validated Cart & Final Bill**: Add products, adjust quantities, remove items, and view the final payable amount calculated on the backend using prices fetched directly from SQLite.

## Project Structure

```text
ScanKart/
├── LICENSE
├── README.md
├── .gitignore
├── backend/
│   ├── config/config.go
│   ├── database/sqlite.go
│   ├── handlers/
│   │   ├── auth.go
│   │   ├── cart.go
│   │   └── product.go
│   ├── middleware/auth.go
│   ├── models/
│   │   ├── product.go
│   │   └── user.go
│   ├── routes/routes.go
│   ├── main.go
│   ├── main_test.go
│   ├── schema.sql
│   ├── go.mod
│   └── .env.example
└── frontend/
    ├── src/
    │   ├── components/
    │   │   ├── Cart.tsx
    │   │   ├── ProductCard.tsx
    │   │   └── QRScanner.tsx
    │   ├── pages/
    │   │   ├── Login.tsx
    │   │   └── Shopping.tsx
    │   ├── services/api.ts
    │   ├── App.tsx
    │   └── main.tsx
    └── package.json
```

## Prerequisites

- **Go** 1.24+ ([go.dev/dl](https://go.dev/dl/))
- **Node.js** 20+ and **npm** ([nodejs.org](https://nodejs.org/))

No external database server is required—SQLite (`modernc.org/sqlite`) runs embedded with WAL mode enabled and automatically applies `backend/schema.sql` with sample products on startup.

## Environment Variables (`backend/.env.example`)

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port for the Go backend |
| `DATABASE_PATH` | `./scankart.db` | Path to the SQLite database file |
| `SESSION_SECRET` | `dev-insecure-secret-change-me` | HMAC-SHA256 secret for signing session cookies |
| `FRONTEND_URL` | `http://localhost:5173` | Allowed CORS origin for the frontend |
| `COOKIE_SECURE` | `false` | Set to `true` when serving over HTTPS |

## Running in Development

### 1. Backend

```bash
cd backend
go run .
```

The server starts on `http://localhost:8080`, creates `scankart.db`, and seeds sample products (`SKU-1001` through `SKU-1005`).

### 2. Frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser. Vite proxies `/auth` and `/api` requests to `http://localhost:8080`.

## Build & Test Instructions

### Backend Build & Tests

```bash
cd backend
go vet ./...
go test -v ./...
go build -o scankart-server .
```

On Windows PowerShell:

```powershell
cd backend
go vet ./...
go test -v ./...
go build -o scankart-server.exe .
```

### Frontend Production Build

```bash
cd frontend
npm install
npm run build
```

The compiled static assets are output to `frontend/dist/`. You can preview the production bundle locally with:

```bash
npm run preview
```

## API Documentation

### Authentication (Public)

| Method | Endpoint | Body | Description |
|---|---|---|---|
| `POST` | `/auth/signup` | `{ "username", "password" }` | Register a new user (username 3–50 chars, password ≥ 6 chars) and set session cookie |
| `POST` | `/auth/login` | `{ "username", "password" }` | Verify credentials with `bcrypt` and set session cookie |
| `POST` | `/auth/logout` | — | Clear the `scankart_session` cookie |
| `GET` | `/health` | — | Health check (`{ "status": "ok" }`) |

### Protected Endpoints (Require `scankart_session` Cookie)

| Method | Endpoint | Body | Description |
|---|---|---|---|
| `GET` | `/api/me` | — | Return the currently authenticated user |
| `GET` | `/api/products/:sku` | — | Fetch product details, unit price, and stock quantity from SQLite |
| `GET` | `/api/cart` | — | Return current user's cart items and calculated `final_amount` |
| `POST` | `/api/cart/add` | `{ "sku", "quantity" }` | Add or increment a product in the cart (validated against stock) |
| `PATCH` | `/api/cart/:sku` | `{ "quantity" }` | Update item quantity (or remove if `0`, validated against stock) |
| `DELETE` | `/api/cart/:sku` | — | Remove a product from the cart |
| `GET` | `/api/cart/total` | — | Recalculate and return the final bill using live SQLite prices |

## Database Schema (`backend/schema.sql`)

- **`users`**: `id`, `username` (UNIQUE), `password_hash`, `created_at`
- **`products`**: `id`, `sku` (UNIQUE), `name`, `description`, `image_url`, `price`, `stock_quantity`

## Sample Product SKUs

The database seeds these SKUs automatically on first run:

- `SKU-1001` — Organic Milk 1L ($3.49, stock: 25)
- `SKU-1002` — Sourdough Bread ($4.99, stock: 15)
- `SKU-1003` — Espresso Beans 250g ($11.50, stock: 12)
- `SKU-1004` — Sparkling Water 500ml ($1.25, stock: 40)
- `SKU-1005` — Dark Chocolate Bar ($2.99, stock: 0 — out of stock)

## License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.
