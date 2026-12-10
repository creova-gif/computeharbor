## Why

<!-- Link the issue or describe the motivation for this change. -->

## What changed

<!-- Concise summary of the implementation and modified files. -->

## Moat

<!-- Which moat does this strengthen (see docs/strategy/moat-register.yaml)?
     If none, why is it necessary (usability/security/reliability/commercial)?
     Does it regress any protected capability (telemetry→profiles→placement,
     org isolation, checkpoint parity, measured billing)? -->

## Verification

- [ ] `go test -race ./...`
- [ ] `ruff check`
- [ ] `mypy --strict`
- [ ] `pytest`
- [ ] Benchmarks/evidence claims are labeled by evidence class (Unit/Lab/Pilot/Production)
