VENV_BIN := .venv/bin
PYTEST := $(VENV_BIN)/pytest
MYPY := $(VENV_BIN)/mypy
RUFF := $(VENV_BIN)/ruff

BIN_DIR := bin
BINARY := $(BIN_DIR)/computeharbor

.PHONY: build test test-go test-py test-e2e lint bench chaos demo eta-calibration clean

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BINARY) ./control-plane/cmd/computeharbor

test: test-go test-py

test-go:
	go test -race ./...

test-py:
	$(PYTEST) worker/tests

test-e2e:
	$(PYTEST) tests/e2e

chaos:
	$(PYTEST) tests/chaos

demo:
	@test -x $(VENV_BIN)/python || { echo "demo: .venv missing — create it and 'pip install -e \".[dev]\"' first"; exit 1; }
	PYTHONPATH=worker/src $(VENV_BIN)/python tests/chaos/test_sigterm_preemption.py

eta-calibration:
	@test -x $(VENV_BIN)/python || { echo "eta-calibration: .venv missing — create it and 'pip install -e \".[dev]\"' first"; exit 1; }
	$(VENV_BIN)/python experiments/eta-calibration/run_calibration.py

lint:
	@unformatted="$$(gofmt -l pkg control-plane)"; \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	go vet ./...
	$(RUFF) check worker tests
	$(MYPY) --strict worker/src worker/tests tests/chaos tests/e2e

bench:
	go test -run=^$$ -bench=. -benchmem ./pkg/cost ./pkg/orchestrator

clean:
	rm -rf $(BIN_DIR) .pytest_cache .mypy_cache .ruff_cache
