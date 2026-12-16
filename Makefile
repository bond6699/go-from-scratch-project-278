COVERAGE_MIN ?= 40

.PHONY: run lint lint-fix audit test test-with-cover test-coverage 

run:
	air
lint:
	golangci-lint run
lint-fix:
	golangci-lint run --fix
audit:
	govulncheck ./...
test:
	go test -cover -v ./...
test-with-cover:
	go test -coverprofile=coverage.out ./...  && go tool cover -html=coverage.out
test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | awk -v min=$(COVERAGE_MIN) '/total:/ { \
		gsub("%", "", $$NF); \
		if ($$NF < min) { \
			printf "FAIL: Coverage %.1f%% is below threshold %s%%\n", $$NF, min; \
			exit 1; \
		} else { \
			printf "PASS: Coverage %.1f%% meets threshold %s%%\n", $$NF, min; \
		} \
	}'