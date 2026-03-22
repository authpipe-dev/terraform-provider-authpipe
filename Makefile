.PHONY: build test testacc install

build:
	go build -o terraform-provider-authpipe

test:
	go test ./... -v

testacc:
	TF_ACC=1 go test ./... -v -timeout 120m

install: build
	mkdir -p ~/.terraform.d/plugins/registry.terraform.io/mataki/authpipe/0.0.1/$(shell go env GOOS)_$(shell go env GOARCH)
	cp terraform-provider-authpipe ~/.terraform.d/plugins/registry.terraform.io/mataki/authpipe/0.0.1/$(shell go env GOOS)_$(shell go env GOARCH)/
