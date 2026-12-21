.PHONY: db-up db-down migrate-up migrate-down sqlc seed backend-run backend-test frontend-dev frontend-build

MYSQL_DSN ?= mysql://kasir_user:kasirpassword@tcp(localhost:3306)/business_management

db-up:
	docker compose up -d mysql

db-down:
	docker compose down

migrate-up:
	migrate -path backend/migrations -database "$(MYSQL_DSN)" up

migrate-down:
	migrate -path backend/migrations -database "$(MYSQL_DSN)" down 1

sqlc:
	cd backend && sqlc generate

seed:
	cd backend && go run ./cmd/seed

backend-run:
	cd backend && go run ./cmd/api

backend-test:
	cd backend && go test -v ./...

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build
