SERVICES := identity-service passenger-service driver-service ride-service dispatch-service location-service pricing-service payment-wallet-service notification-service operations-service

.PHONY: dev down infra test lint build migrate seed

infra:
	docker compose up -d postgres redis nats

dev:
	docker compose up --build -d

down:
	docker compose down

test:
	@cd backend/packages/shared-technical-libraries && go test -race ./...
	@for s in $(SERVICES); do \
		echo "=== Testing $$s ==="; \
		(cd backend/services/$$s && go test -race ./...); \
	done

lint:
	@cd backend/packages/shared-technical-libraries && go vet ./...
	@for s in $(SERVICES); do \
		echo "=== Vetting $$s ==="; \
		(cd backend/services/$$s && go vet ./...); \
	done

build:
	@for s in $(SERVICES); do \
		echo "=== Building $$s ==="; \
		(cd backend/services/$$s && go build -o bin/api ./cmd/api); \
	done

migrate:
	@echo "Migrations are automatically applied on service startup via db.RunMigrations."

seed:
	@echo "Seeding development data..."
	./infrastructure/local/seed-dev.sh
