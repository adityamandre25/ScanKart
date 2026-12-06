# ScanKart — QR-Based Shopping & Billing

A simple, functional QR-based shopping and billing application built with **Go (Echo)**, **SQLite**, and **React + TypeScript + Vite + Tailwind CSS**.

## Features

- **Username & Password Authentication**: Sign up and sign in using bcrypt-hashed passwords and HMAC-SHA256 signed `HttpOnly` session cookies.
- **QR Code Scanning**: Scan product QR codes (containing only the product SKU) using the device camera (`html5-qrcode`) with a built-in duplicate-scan cooldown and manual SKU lookup fallback.
- **Product Lookup**: Fetches live product details, stock availability, and unit price from SQLite.
- **Shopping Cart & Final Bill**: Add products, adjust quantities, remove items, and view the server-validated final payable amount.

## Project Structure

```text
ScanKart/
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

- **Go** 1.24+ ([golang.org/dl](https://go.dev/dl/))
- **Node.js** 20+ and **npm** ([nodejs.org](https://nodejs.org/))

No external database server is required—SQLite (`modernc.org/sqlite`) runs embedded and automatically initializes `schema.sql` with sample products on startup.

## Environment Variables (`backend/.env.example`)

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port for the Go backend |
| `DATABASE_PATH` | `./scankart.db` | Path to the SQLite database file |
| `SESSION_SECRET` | `dev-insecure-secret-change-me` | HMAC secret for signing session cookies |
| `FRONTEND_URL` | `http://localhost:5173` | Allowed CORS origin for the frontend |
| `COOKIE_SECURE` | `false` | Set to `true` when serving over HTTPS |

## Running the Backend

```bash
cd backend
go run .
```

The server starts on `http://localhost:8080`, creates `scankart.db`, and seeds sample products (`SKU-1001` through `SKU-1005`).

To run backend checks and tests:

```bash
cd backend
go vet ./...
go test -v ./...
```

## Running the Frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser. Vite proxies `/auth` and `/api` requests to `http://localhost:8080`.

## Sample Product SKUs

The database seeds these SKUs automatically on first run:

- `SKU-1001` — Organic Milk 1L ($3.49)
- `SKU-1002` — Sourdough Bread ($4.99)
- `SKU-1003` — Espresso Beans 250g ($11.50)
- `SKU-1004` — Sparkling Water 500ml ($1.25)
- `SKU-1005` — Dark Chocolate Bar ($2.99, out of stock)
