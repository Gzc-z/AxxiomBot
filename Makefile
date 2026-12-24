# Container
APP   = axxiom

# Compose
COMPOSE = docker compose -f docker-compose.yaml

# config
MSG_ARGS = $(filter-out $@,$(MAKECMDGOALS))
MSG ?= $(MSG_ARGS)
PATHGO = cmd/bot
RUN = go run $(PATHGO)/main.go $(MSG_ARGS)

.PHONY: msg

# --- setup ---

run: stop
	$(info using $(COMPOSE))
	@$(COMPOSE) up $(APP) -d --build
	@$(COMPOSE) logs $(APP) -f

up:
	@$(COMPOSE) up $(APP) -d

down: stop
stop:
	@$(COMPOSE) down $(APP)

logs:
	@$(COMPOSE) logs $(APP) -f


restart:
	@$(COMPOSE) restart $(APP)

build:
	@$(COMPOSE) build $(APP) --no-cache

# --- cleanup ---

clean:
	@$(COMPOSE) down -v --remove-orphans
	@$(COMPOSE) rm -vsf

# --- tests ---

test:
	@go test -count=1 ./...

test-ping:
	@go test -v -count=1 -tags=integration -run '^TestPing' ./...

bash:
	@$(COMPOSE) exec $(APP) /bin/env bash

msg:
	@go run ./internal/scripts/msg.go
