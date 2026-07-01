DSS_REF ?= origin/main

.PHONY: submodules
submodules:
	git submodule update --init --recursive

.PHONY: dss-submodules
dss-submodules:
	git -C upstream/dss submodule update --init --recursive

.PHONY: bump-latest
bump-latest: submodules
	git -C upstream/dss fetch --tags origin
	git -C upstream/dss checkout $(DSS_REF)
	$(MAKE) dss-submodules
	$(MAKE) generate-current
	go mod tidy
	$(MAKE) test

.PHONY: generate
generate: submodules generate-current

.PHONY: generate-current
generate-current:
	oapi-codegen -config interuss/gen/scdv1/oapi-codegen.yaml upstream/dss/interfaces/astm-utm/Protocol/utm.yaml
	oapi-codegen -config interuss/gen/ridv1/oapi-codegen.yaml upstream/dss/interfaces/rid/v1/remoteid/augmented.yaml
	oapi-codegen -config interuss/gen/ridv2/oapi-codegen.yaml upstream/dss/interfaces/rid/v2/remoteid/updated.yaml
	oapi-codegen -config interuss/gen/auxv1/oapi-codegen.yaml upstream/dss/interfaces/aux_/aux_.yaml

.PHONY: test
test:
	go test ./...
