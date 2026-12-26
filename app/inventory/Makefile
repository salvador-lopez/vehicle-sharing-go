mysqlUser=inventory
mysqlPassword=inventory
mysqlDatabase=inventory_test
mysqlHost=localhost
mysqlPort=3308

mock-gen: goa-gen-vehicle
	go generate ./...

# Generates all the mocks for this Inventory Context including the generation of common pkg mocks
mock-gen-with-pkg:
	$(MAKE) mock-gen
	$(MAKE) -C ../../pkg mock-gen

mock-clean:
	@find . -type f -name '*_mock.go' -delete
	@cd ../../pkg && $(MAKE) mock-clean

unit-test: goa-gen-vehicle mock-gen
	@CGO_ENABLED=1 go test ./... -tags=unit -race

integration-test: export MYSQL_USER=$(mysqlUser)
integration-test: export MYSQL_PASSWORD=$(mysqlPassword)
integration-test: export MYSQL_DATABASE=$(mysqlDatabase)
integration-test: export MYSQL_HOST=$(mysqlHost)
integration-test: export MYSQL_PORT=$(mysqlPort)
integration-test: goa-gen-vehicle mock-gen
	@CGO_ENABLED=1 go test ./... -tags=integration -p 1 -race

# Dev TLS certificates: generated only when missing. Delete certs/ to regenerate.
dev-certs: certs/server.crt

certs/server.crt:
	mkdir -p certs
	go run ./cmd/devcerts \
		--out certs \
		--cn inventory-api \
		--dns localhost,inventory-api.vehicle-sharing.local

# OPENAPI 3 Generation approaches:

goa-gen-vehicle:
	goa gen vehicle-sharing-go/app/inventory/internal/vehicle/handler/goa/design \
		-o internal/vehicle/handler/goa

swaggo-gen-vehicle:
	swag init \
		-g api_docs.go \
	  	-d internal/vehicle/handler/swago-annotations,internal/vehicle/projection,internal/vehicle/command,$(PKG_DIR) \
	  	-o internal/vehicle/handler/swago-annotations/docs \
	  	--parseDependency \
	  	--v3.1 true

run-rest-api-goa:
	go run ./cmd/vehicle/rest-api goa

run-rest-api-goa-secure: dev-certs
	go run ./cmd/vehicle/rest-api goa --secure

run-rest-api-net-http:
	go run ./cmd/vehicle/rest-api net-http

run-rest-api-net-http-secure: dev-certs
	go run ./cmd/vehicle/rest-api net-http --secure

run-rest-api-gin:
	go run ./cmd/vehicle/rest-api gin

run-rest-api-gin-secure: dev-certs
	go run ./cmd/vehicle/rest-api gin --secure

# Config files are copied from the committed *.yaml.dist templates only when missing.
cmd/vehicle/message-relay/cmd/message-relay.yaml cmd/vehicle/domain-event-consumer/cmd/consumer.yaml:
	cp $@.dist $@

run-message-relay: cmd/vehicle/message-relay/cmd/message-relay.yaml
	go run ./cmd/vehicle/message-relay run

run-domain-event-consumer: cmd/vehicle/domain-event-consumer/cmd/consumer.yaml
	go run ./cmd/vehicle/domain-event-consumer start
