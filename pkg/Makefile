mysqlUser=inventory
mysqlPassword=inventory
mysqlDatabase=inventory_test
mysqlMessageRelayDatabase=message_relay_test
mysqlHost=localhost
mysqlPort=3308

mock-gen:
	go generate ./...

mock-clean:
	@find . -type f -name '*_mock.go' -delete

unit-test: mock-gen
	@CGO_ENABLED=1 go test ./... -tags=unit -race

integration-test: export MYSQL_USER=$(mysqlUser)
integration-test: export MYSQL_PASSWORD=$(mysqlPassword)
integration-test: export MYSQL_DATABASE=$(mysqlDatabase)
integration-test: export MYSQL_MESSAGE_RELAY_DATABASE=$(mysqlMessageRelayDatabase)
integration-test: export MYSQL_HOST=$(mysqlHost)
integration-test: export MYSQL_PORT=$(mysqlPort)
integration-test: mock-gen
	@CGO_ENABLED=1 go test ./... -tags=integration -p 1 -race

# Mutation sweep with Gremlins (docs/howto/mutation-testing.md), e.g.
#   make mutation-test PKG=./security/pki
#   make mutation-test PKG=./security/tlsconfig MUTATION_TAGS=integration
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
mutation-test: export MYSQL_MESSAGE_RELAY_DATABASE=$(mysqlMessageRelayDatabase)
mutation-test: export MYSQL_HOST=$(mysqlHost)
mutation-test: export MYSQL_PORT=$(mysqlPort)
mutation-test: mock-gen
	@test -n "$(PKG)" || { echo "usage: make mutation-test PKG=./security/pki [MUTATION_TAGS=integration]"; exit 1; }
	$(GREMLINS) unleash --tags $(MUTATION_TAGS) $(MUTATION_SCOPE) --output-diff-statuses l $(PKG)
