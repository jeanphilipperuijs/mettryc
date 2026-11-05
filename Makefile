.PHONY: build test vet clean release

BUILD_PATH := build
FILENAME := mettryc
BINARY_NAME := $(BUILD_PATH)/$(FILENAME)

VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -s -w -X main.Version=$(VERSION)

TARGETS := \
    linux_amd64 \
    linux_arm64 \
    darwin_arm64 \
    darwin_amd64 \
    windows_amd64

test:
	go test ./...

vet:
	go vet ./...

GO_SOURCES := $(shell find cmd internal -type f -name '*.go')

$(BUILD_PATH)/$(FILENAME)-%: $(GO_SOURCES) go.mod go.sum
	mkdir -p $(BUILD_PATH)
	GOOS=$(word 1,$(subst _, ,$*)) \
	GOARCH=$(word 2,$(subst _, ,$*)) \
	go build -trimpath -ldflags "$(LDFLAGS)" -o $@ ./cmd/mettryc

build: $(foreach t,$(TARGETS),$(BINARY_NAME)-$(t))

clean:
	rm -rf $(BUILD_PATH)

# Release packages
release: test vet build
	@for t in $(TARGETS); do \
		platform=$$t; \
		bin="$(BINARY_NAME)-$$platform"; \
		if echo $$platform | grep -q windows; then \
			(cd $(BUILD_PATH) && zip -q "$(FILENAME)-$(VERSION)-$$platform.zip" "$(FILENAME)-$$platform"); \
		else \
			tar -C $(BUILD_PATH) -czf "$(BUILD_PATH)/$(FILENAME)-$(VERSION)-$$platform.tar.gz" "$(FILENAME)-$$platform"; \
		fi; \
	done
	cd $(BUILD_PATH) && sha256sum $(FILENAME)-$(VERSION)-* > SHA256SUMS

.PHONY: container

REGISTRY := regist.ruijs.fr
IMAGE_NAME := muur
TAG := $(shell git describe --tags --always --dirty)
PLATFORMS := linux/amd64,linux/arm64
BUILDER := muur-builder

container:
	# 1. Create builder (ignore if exists)
	#@podman buildx inspect ${BUILDER} >/dev/null 2>&1 || podman buildx create ${BUILDER}
	#@podman buildx use ${BUILDER}
	#@podman buildx inspect --bootstrap
	
	# 2. Build images for each arch locally
	podman buildx build \
		--platform linux/amd64 \
		--tag ${REGISTRY}/${IMAGE_NAME}:${TAG}-amd64 \
		--load \
		.
	podman buildx build \
		--platform linux/arm64 \
		--tag ${REGISTRY}/${IMAGE_NAME}:${TAG}-arm64 \
		--load \
		.

	# 3. Push separately
	podman push ${REGISTRY}/${IMAGE_NAME}:${TAG}-amd64
	podman push ${REGISTRY}/${IMAGE_NAME}:${TAG}-arm64