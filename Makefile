.PHONY: up
up:
	docker compose -f docker/docker-compose.yml up --build -d

.PHONY: down
down:
	docker compose -f docker/docker-compose.yml down --remove-orphans
