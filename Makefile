include .env

postgres:
	docker run --name ${DB_DOCKER_CONTAINER} -p 5432:5432 -e POSTGRES_USER=${DB_USER} -e POSTGRES_PASSWORD=${DB_PASSWORD} -d postgres:18-alpine

createdb:
	docker exec -it ${DB_DOCKER_CONTAINER} createdb --username=${DB_USER} --owner=${DB_USER} ${DB_NAME}

run: build stop_containers start-docker
	@echo "Starting db docker container"
	docker start ${DB_DOCKER_CONTAINER}
	@echo "Starting backend..."
	@env PORT=${PORT} DSN=${DSN} ./${BINARY_NAME}  &
	@echo "Backend started!"

start:
	@env PORT=${PORT} DSN=${DSN} ./${BINARY_NAME}  &
	@echo "Backend started!"

build:
	@echo "Building backend"
	go build -o ${BINARY_NAME} cmd/server/main.go
	@echo "Binary build!"

stop_containers:
	@echo "Stoping all docker containers..."
	if [ $$(docker ps -q) ]; then \
		echo "found and stopped containers..."; \
		docker stop $$(docker ps -q); \
	else \
		echo "no active containers found..."; \
	fi
