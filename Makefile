.PHONY: run lint lint-fix audit
run:
	air
lint:
	golangci-lint run
lint-fix:
	golangci-lint run --fix
audit:
	govulncheck ./...