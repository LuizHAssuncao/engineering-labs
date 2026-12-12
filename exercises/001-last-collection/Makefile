ifneq ($(strip $(LAB_CA_BUNDLE)),)
export COMPOSE_FILE := compose.yaml:compose.ca.yaml
endif

COMPOSE = docker compose
RUN = $(COMPOSE) exec -T -e 'CHECK_DATABASE_URL=postgres://postgres@db:5432/dispatch?sslmode=disable&application_name=lab' api

.PHONY: start stop reset test verify normal rush load logs sql metrics stats

start:
	$(COMPOSE) up --build --wait -d

stop:
	$(COMPOSE) down

reset:
	$(COMPOSE) down --volumes
	$(MAKE) start

test: start
	$(RUN) go test -count=1 -tags=integration ./...

verify: test
	@status=0; $(RUN) traffic -verify || status=1; \
	$(RUN) go test -count=1 -tags=acceptance ./internal/exercise || status=1; \
	exit $$status

normal rush:
	$(RUN) traffic -scenario $@

load:
	$(RUN) traffic $(ARGS)

logs:
	$(COMPOSE) logs -f --tail=50 api

sql:
	$(COMPOSE) exec db psql -U postgres -d dispatch

metrics:
	@$(COMPOSE) exec -T api curl -fsS http://127.0.0.1:8096/metrics

stats:
	$(COMPOSE) stats --no-stream
