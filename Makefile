-include .env
export

DB_HOST     ?= localhost
DB_PORT     ?= 5432
DB_USER     ?= postgres
DB_PASSWORD ?= secret
DB_NAME     ?= myapp_db

DB_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
MIGRATIONS_DIR := migrations

ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
$(eval $(ARGS):;@:)

.PHONY: bd up down

# /make bd <name>
bd:
	@if [ -z "$(ARGS)" ]; then \
		exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(ARGS)

.PHONY: bd up down force
# /make up or /make up 1
up: 
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up $(ARGS)

# /make down or /make down 1
down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down $(ARGS)

force:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" force $(ARGS)

.PHONY: proto

proto:
	protoc -I api/proto \
		--go_out=pkg/pb --go_opt=paths=source_relative \
		--go-grpc_out=pkg/pb --go-grpc_opt=paths=source_relative \
		api/proto/auction/v1/auction.proto \
		api/proto/auction/v1/auth.proto