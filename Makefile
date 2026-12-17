include Makefile.vars

# LOCKERS_PATH is defined on env vars and on Makefile.vars (both ignored by git)
GIT_SHA := $(shell git rev-parse --short HEAD)
GIT_TAG := $(shell git describe --tags --abbrev=0)

.PHONY: build
build:
	docker buildx build \
	--push \
	--no-cache \
	--platform linux/amd64,linux/arm64 \
	--build-arg GIT_TAG=$(GIT_TAG) \
	--build-arg GIT_SHA=$(GIT_SHA) \
	-t coutito/depot:$(GIT_SHA) .

.PHONY: dev
dev:
	docker run --rm \
		-p 3001:3000 \
		-v ${PWD}:/app \
		-v $(LOCKERS_PATH):$(LOCKERS_PATH) \
		-v .env:/app/.env \
		--workdir /app \
		--cpus="1" \
		--memory="512M" \
		--name depot \
		cosmtrek/air:latest

	docker logs -f depot
 
