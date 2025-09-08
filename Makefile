.PHONY: up down logs psql init test

up:
	docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f

psql:
	docker-compose exec postgres psql -U library_user -d library_db

init: up
	@echo "Waiting for database to initialize..."
	sleep 5
	go run main.go

test:
	go test ./...

clean: down
	docker volume rm library-system_postgres_data