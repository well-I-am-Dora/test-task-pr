generate:
	go tool oapi-codegen -config oapi-codegen.yml ./api/openapi.yml

mocks:
	 PATH="$(LOCAL_BIN):$(PATH)" go generate ./...