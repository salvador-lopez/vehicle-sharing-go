mock-gen:
	$(MAKE) -C app/inventory mock-gen
	$(MAKE) -C pkg mock-gen

unit-test:
	$(MAKE) -C pkg unit-test
	$(MAKE) -C app/inventory unit-test

integration-test:
	$(MAKE) -C pkg integration-test
	$(MAKE) -C app/inventory integration-test

# Mutation sweep (Gremlins): every module, or one with MODULE (PKG relative to it), e.g.
#   make mutation-test
#   make mutation-test MUTATION_TAGS=integration
#   make mutation-test MODULE=pkg PKG=./security/pki
mutation-test:
ifdef MODULE
	$(MAKE) -C $(MODULE) mutation-test
else
	@test -z "$(PKG)" || { echo "PKG is relative to a module: add MODULE=pkg|app/inventory"; exit 1; }
	$(MAKE) -C pkg mutation-test
	$(MAKE) -C app/inventory mutation-test
endif

goa-gen:
	$(MAKE) -C app/inventory goa-gen-vehicle

swaggo-gen:
	$(MAKE) -C app/inventory swaggo-gen-vehicle \
		PKG_DIR=$$(realpath pkg/http/rest)

# Services: delegated to app/inventory so they run from the module root.
dev-certs run-rest-api-goa run-rest-api-goa-secure run-rest-api-net-http run-rest-api-net-http-secure \
run-rest-api-gin run-rest-api-gin-secure run-message-relay run-domain-event-consumer:
	$(MAKE) -C app/inventory $@

# Documentation checks (Docker): Mermaid diagrams render and relative links/anchors resolve.
MERMAID_CLI_IMAGE = minlag/mermaid-cli:12.0.0
LYCHEE_IMAGE = lycheeverse/lychee:0.24.2

docs-check: docs-check-mermaid docs-check-links

docs-check-mermaid:
	@echo "==> Checking Mermaid diagrams render"
	@docker run --rm -v "$(CURDIR)":/data:ro \
		--entrypoint sh $(MERMAID_CLI_IMAGE) \
		-c 'set -e; for f; do echo "mermaid: $$f"; /home/mermaidcli/node_modules/.bin/mmdc -p /puppeteer-config.json -q -i "$$f" -o /tmp/out.md; done' \
		sh $$(git grep -l '^```mermaid' -- '*.md')

docs-check-links:
	@echo "==> Checking relative links and anchors"
	@docker run --rm -v "$(CURDIR)":/input:ro $(LYCHEE_IMAGE) \
		--offline --include-fragments --hidden '/input/**/*.md'

# Network tools for the eavesdropping demo (tools/sniffer).
SNIFFER_IMAGE = vehicle-sharing-go/sniffer

sniffer:
	@echo "==> Building $(SNIFFER_IMAGE)"
	@docker build -q -t $(SNIFFER_IMAGE) tools/sniffer >/dev/null
