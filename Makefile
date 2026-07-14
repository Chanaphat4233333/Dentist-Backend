
export
 
DOCKER_IMG=Dentist-Backend/develop
VERSION=v0.0.1

BINARY_NAME=app
BINARY_PATH=./tmp/$(BINARY_NAME)
OUTPUT_DIR=./out

ifeq (${CI}, true)
	VERSION=${CI_COMMIT_REF_NAME}-build${CI_PIPELINE_ID}
	DOCKER_IMG=${CI_REGISTRY_IMAGE}:${CI_COMMIT_REF_NAME}
endif

clean:
	rm -rf $(OUTPUT_DIR)

version:
	echo ${VERSION}

# Run with Air for hot reload
run:
	@if ! command -v air > /dev/null 2>&1 && [ ! -f "$(shell go env GOPATH)/bin/air" ]; then \
		echo "Air is not installed. Installing..."; \
		go install github.com/air-verse/air@latest; \
	fi
	@export PATH="$(shell go env GOPATH)/bin:$$PATH" && \
	if command -v air > /dev/null 2>&1; then \
		air; \
	elif [ -f "$(shell go env GOPATH)/bin/air" ]; then \
		$(shell go env GOPATH)/bin/air; \
	else \
		echo "Error: Air binary not found. Please install it manually: go install github.com/air-verse/air@latest"; \
		exit 1; \
	fi

dev:
	go run -ldflags "-X 'main.Version=${VERSION}'" cmd/server/main.go start 

compile:
	env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X 'main.Version=${VERSION}'" -o $(OUTPUT_DIR)/server ./cmd/server/main.go

build-mac: compile-for-build-mac
	docker buildx build --platform linux/amd64 -t $(DOCKER_IMG):$(VERSION) --load .

compile-for-build-mac:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X 'main.Version=${VERSION}'" -o $(OUTPUT_DIR)/server ./cmd/server/main.go


push:
	docker push ${DOCKER_IMG}:${VERSION}

build-compile:
	@mkdir -p $(OUTPUT_DIR)
	env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X 'main.Version=${VERSION}'" -o $(OUTPUT_DIR)/server ./cmd/server/main.go

build-docker: build-compile
	DOCKER_BUILDKIT=0 docker build --rm -t ${DOCKER_IMG}:${VERSION} .
