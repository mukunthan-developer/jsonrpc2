# Contributing

1. Keep the implementation dependency-free; standard-library dependencies only.
2. Add tests for protocol behavior and edge cases.
3. Run gofmt on changed Go files.
4. Run go test ./..., go test -race ./..., and go vet ./....
5. Update README.md and CHANGELOG.md when public behavior changes.

Discuss public API changes before implementation to preserve compatibility.
