.PHONY: check fmt test vet

check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	@deps="$$(go list -deps ./core)"; \
	if echo "$$deps" | grep -Eq 'superAgent/(store|sources|runtime|host|cmd)'; then \
		echo "core must not import outer layers:"; \
		echo "$$deps" | grep -E 'superAgent/(store|sources|runtime|host|cmd)'; \
		exit 1; \
	fi
	go test ./...

fmt:
	gofmt -w .

test:
	go test ./...

vet:
	go vet ./...
