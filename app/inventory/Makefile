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

# Mutation sweep with Gremlins (docs/howto/mutation-testing.md), e.g.
#   make mutation-test PKG=./internal/vehicle/command
#   make mutation-test PKG=./internal/vehicle/database/gorm MUTATION_TAGS=integration
# Unit runs only use the tests of the mutated packages. Integration runs also use the tests
# of the packages that depend on them (test/integration/...), with coverage measured on PKG.
GREMLINS = go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2
MUTATION_TAGS ?= unit
ifeq ($(MUTATION_TAGS),integration)
# --coverpkg takes a comma-separated list; PKG is space-separated.
MUTATION_SCOPE = --cross-package --coverpkg $$(echo $(PKG) | tr ' ' ',')
endif

mutation-test: export MYSQL_USER=$(mysqlUser)
mutation-test: export MYSQL_PASSWORD=$(mysqlPassword)
mutation-test: export MYSQL_DATABASE=$(mysqlDatabase)
mutation-test: export MYSQL_HOST=$(mysqlHost)
mutation-test: export MYSQL_PORT=$(mysqlPort)
mutation-test: goa-gen-vehicle mock-gen
	@test -n "$(PKG)" || { echo "usage: make mutation-test PKG=./internal/vehicle/command [MUTATION_TAGS=integration]"; exit 1; }
	$(GREMLINS) unleash --tags $(MUTATION_TAGS) $(MUTATION_SCOPE) --output-diff-statuses l $(PKG)

# Dev TLS certificates in certs/ (ca.crt, server.crt, server.key). CERTS_SOURCE chooses who
# issues them:
#   chain        root CA -> intermediate -> server; clients trust the root
#   self-signed  self-signed server certificate; clients pin it (ca.crt is the same file)
# They are generated only when missing or when CERTS_SOURCE changes, so clients can keep
# their ca.crt. Delete certs/ to regenerate.
CERTS_SOURCE ?= chain
CERTS_CN := inventory-api
CERTS_DNS := localhost,inventory-api.vehicle-sharing.local

dev-certs: certs/.source-$(CERTS_SOURCE)

certs/.source-chain:
	rm -rf certs && mkdir certs
	go run ./cmd/devcerts --out certs --cn $(CERTS_CN) --dns $(CERTS_DNS)
	touch $@

certs/.source-self-signed:
	rm -rf certs && mkdir certs
	go run ./cmd/devcerts --self-signed --out certs --cn $(CERTS_CN) --dns $(CERTS_DNS)
	touch $@

certs/.source-%:
	$(error unknown CERTS_SOURCE '$*': use chain or self-signed)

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
