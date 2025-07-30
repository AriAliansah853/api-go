# POS App with Gin (Golang)

A simple Point-of-Sale API built with Gin and GORM using SQLite.

## Features

- Product CRUD
- Create transactions
- View transaction history
- SQLite database

## Setup

```bash
git clone <repo>
cd pos-gin-app
go mod init pos-gin-app
go get
go run main.go
```

## API Endpoints

### Products
- `GET /api/products`
- `POST /api/products` (body: `{ "name": "Item", "price": 10000 }`)
- `PUT /api/products/:id`
- `DELETE /api/products/:id`

### Transactions
- `POST /api/transactions` (body: `{ "product_id": 1, "quantity": 2 }`)
- `GET /api/transactions`

Database file will be created automatically as `pos.db`.

---