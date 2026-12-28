.PHONY: db-up db-down migrate-up migrate-down sqlc seed backend-run backend-test test-unit test-integration test-coverage test-db-migrate test-frontend test frontend-dev frontend-build

MYSQL_DSN ?= mysql://kasir_user:kasirpassword@tcp(localhost:3306)/business_management
TEST_DATABASE_URL ?= kasir_user:change_me_in_local_env@tcp(127.0.0.1:3307)/business_management_test?charset=utf8mb4&parseTime=True&loc=UTC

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

test-unit:
	cd backend && go test -race -v ./internal/... ./pkg/... ./tests/testutil/...

test-db-migrate:
	migrate -path backend/migrations -database "mysql://$(TEST_DATABASE_URL)" up

test-integration:
	cd backend && go test -tags=integration -v ./tests/...

test-coverage:
	cd backend && go test -coverprofile=coverage.out ./internal/... ./pkg/... && go tool cover -func=coverage.out

test-frontend:
	cd frontend && npm test

test: test-unit test-frontend

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build
