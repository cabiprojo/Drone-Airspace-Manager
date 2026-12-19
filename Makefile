.PHONY: proto proto-lint proto-go proto-py

proto: proto-lint proto-go proto-py

proto-lint:
	buf lint proto

# Go stubs -> fleet/gen/ (needs protoc-gen-go and protoc-gen-go-grpc on PATH)
proto-go:
	PATH="$$PATH:$$(go env GOPATH)/bin" buf generate proto

# Python stubs -> sim/gen/
proto-py:
	mkdir -p sim/gen
	cd sim && uv run --group dev python -m grpc_tools.protoc -I ../proto \
		--python_out=gen --pyi_out=gen --grpc_python_out=gen ../proto/dam.proto
