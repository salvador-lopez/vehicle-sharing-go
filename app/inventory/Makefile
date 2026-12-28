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
#   make mutation-test                                   every package, unit tests
#   make mutation-test MUTATION_TAGS=integration         MUTATION_INTEGRATION_PKGS
#   make mutation-test PKG=./internal/vehicle/command    one or more packages
# Unit runs only use the tests of the mutated packages. Integration runs also use the tests
# of the packages that depend on them (test/integration/...), with coverage measured on the
# mutated packages, so they only mutate packages that integration tests cover.
GREMLINS = go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2
MUTATION_TAGS ?= unit
# Packages tested by test/integration/...: update it when an integration suite is added.
MUTATION_INTEGRATION_PKGS = ./internal/vehicle/database/gorm ./cmd/vehicle/rest-api/bootstrap
# Never mutated: generated code (goa, mocks), test helpers, and cobra glue and main
# packages, which are verified manually (AGENTS.md).
MUTATION_EXCLUDE = -E '/gen/' -E '_mock\.go$$' -E '(^|/)test/' -E '^cmd/(.+/)?cmd/' -E '(^|/)main\.go$$'
ifeq ($(MUTATION_TAGS),integration)
MUTATION_PKGS = $(or $(PKG),$(MUTATION_INTEGRATION_PKGS))
# --coverpkg takes a comma-separated list; the packages are space-separated.
MUTATION_SCOPE = --cross-package --coverpkg $$(echo $(MUTATION_PKGS) | tr ' ' ',')
else
MUTATION_PKGS = $(or $(PKG),./...)
# A full unit run leaves the integration-only packages to the integration sweep.
MUTATION_SCOPE = $(if $(PKG),,$(foreach p,$(patsubst ./%,%,$(MUTATION_INTEGRATION_PKGS)),-E '^$(p)/'))
endif

mutation-test: export MYSQL_USER=$(mysqlUser)
mutation-test: export MYSQL_PASSWORD=$(mysqlPassword)
mutation-test: export MYSQL_DATABASE=$(mysqlDatabase)
mutation-test: export MYSQL_HOST=$(mysqlHost)
mutation-test: export MYSQL_PORT=$(mysqlPort)
mutation-test: goa-gen-vehicle mock-gen
	$(GREMLINS) unleash --tags $(MUTATION_TAGS) $(MUTATION_SCOPE) $(MUTATION_EXCLUDE) --output-diff-statuses l $(MUTATION_PKGS)

# Dev TLS certificates in certs/ (ca.crt, server.crt, server.key). CERTS_SOURCE chooses who
# issues them:
#   chain        root CA -> intermediate -> server; clients trust the root
#   self-signed  self-signed server certificate; clients pin it (ca.crt is the same file)
#   mkcert       mkcert's root CA -> server; the CA lives in MKCERT_CAROOT, outside certs/,
#                and can be added to the OS and browser trust stores with mkcert-install
# They are generated only when missing or when CERTS_SOURCE changes, so clients can keep
# their ca.crt. Delete certs/ to regenerate.
CERTS_SOURCE ?= chain
CERTS_CN := inventory-api
CERTS_DNS := localhost,inventory-api.vehicle-sharing.local
MKCERT_CAROOT := $(CURDIR)/.mkcert

dev-certs: certs/.source-$(CERTS_SOURCE)

certs/.source-chain:
	rm -rf certs && mkdir certs
	go run ./cmd/devcerts --out certs --cn $(CERTS_CN) --dns $(CERTS_DNS)
	touch $@

certs/.source-self-signed:
	rm -rf certs && mkdir certs
	go run ./cmd/devcerts --self-signed --out certs --cn $(CERTS_CN) --dns $(CERTS_DNS)
	touch $@

# mkcert creates its CA in MKCERT_CAROOT on first use and reuses it afterwards, so
# regenerating certs/ keeps ca.crt the same. mkcert has no CN option: the names go in the SANs.
certs/.source-mkcert: | mkcert-check
	rm -rf certs && mkdir certs
	CAROOT=$(MKCERT_CAROOT) mkcert -cert-file certs/server.crt -key-file certs/server.key \
		$$(echo $(CERTS_DNS) | tr ',' ' ')
	chmod 600 certs/server.key
	cp $(MKCERT_CAROOT)/rootCA.pem certs/ca.crt
	touch $@

certs/.source-%:
	$(error unknown CERTS_SOURCE '$*': use chain, self-signed or mkcert)

# Trust mkcert's CA in the OS and browser trust stores (asks for your password), or stop
# trusting it. Only for CERTS_SOURCE=mkcert; uninstall before deleting .mkcert/.
mkcert-install mkcert-uninstall: mkcert-check
	CAROOT=$(MKCERT_CAROOT) mkcert -$(subst mkcert-,,$@)

mkcert-check:
	@command -v mkcert >/dev/null || { echo "mkcert not found: brew install mkcert (and nss for Firefox)"; exit 1; }

.PHONY: mkcert-install mkcert-uninstall mkcert-check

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
