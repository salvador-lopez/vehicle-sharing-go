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
#   make mutation-test                                   every package, unit tests
#   make mutation-test MUTATION_TAGS=integration         MUTATION_INTEGRATION_PKGS
#   make mutation-test PKG=./security/pki                one or more packages
# Unit runs only use the tests of the mutated packages. Integration runs also use the tests
# of the packages that depend on them (test/integration/...), with coverage measured on the
# mutated packages, so they only mutate packages that integration tests cover.
GREMLINS = go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2
MUTATION_TAGS ?= unit
# Packages tested by test/integration/...: update it when an integration suite is added.
MUTATION_INTEGRATION_PKGS = ./database/gorm ./message-relay/source/binlog/mysql \
	./message-relay/source/binlog/redis ./security/tlsconfig
# Never mutated: generated mocks and test helpers.
MUTATION_EXCLUDE = -E '_mock\.go$$' -E '(^|/)test/'
ifeq ($(MUTATION_TAGS),integration)
MUTATION_PKGS = $(or $(PKG),$(MUTATION_INTEGRATION_PKGS))
# --coverpkg takes a comma-separated list; the packages are space-separated.
MUTATION_SCOPE = --cross-package --coverpkg $$(echo $(MUTATION_PKGS) | tr ' ' ',')
else
MUTATION_PKGS = $(or $(PKG),./...)
endif

mutation-test: export MYSQL_USER=$(mysqlUser)
mutation-test: export MYSQL_PASSWORD=$(mysqlPassword)
mutation-test: export MYSQL_DATABASE=$(mysqlDatabase)
mutation-test: export MYSQL_MESSAGE_RELAY_DATABASE=$(mysqlMessageRelayDatabase)
mutation-test: export MYSQL_HOST=$(mysqlHost)
mutation-test: export MYSQL_PORT=$(mysqlPort)
mutation-test: mock-gen
	$(GREMLINS) unleash --tags $(MUTATION_TAGS) $(MUTATION_SCOPE) $(MUTATION_EXCLUDE) --output-diff-statuses l $(MUTATION_PKGS)
