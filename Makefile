.PHONY: migrate-up migrate-down migrate-create lint swagger sqlc

DB_URL = postgres://folderstructure_user:6dfe51e78d9a943db240c5873da54b052ea53cc2daf7a803@localhost:5432/folderstructure_db?sslmode=disable

migrate-down:
	- migrate -database "$(DB_URL)" -path internal/constant/query/schemas -verbose down
migrate-up:
	- migrate -database "$(DB_URL)" -path internal/constant/query/schemas -verbose up	
migrate-create:
	- migrate create -ext sql -dir internal/query/schemas -tz "UTC" $(name)
lint:
	- golangci-lint run --timeout 5m --verbose

swagger:
	-swag fmt && swag init -g cmd/main.go
sqlc:
	cd ./config && sqlc generate
