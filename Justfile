export CGO_ENABLED := "0"

# build locally
build: tidy sqlc
	go build -ldflags "-w -s" -o beetdrop .

# run golangci-lint
lint:
	golangci-lint run

# run go mod tidy
tidy:
	go mod tidy

# generate sqlc code
sqlc:
	sqlc generate

# install to user path
install: tidy build
	go install -ldflags "-w -s" .

# run go test
test:
	go test ./...

# build the container image
docker-build:
	docker build -f Containerfile -t beetdrop .

# run the daemon in a container on :8080, using a copy of the local beets db
docker-run: docker-build
	#!/usr/bin/env sh
	set -eu
	rm -rf tmp
	mkdir -p tmp/watch tmp/music
	sed -e 's#^directory:.*#directory: /music#' \
		-e 's#^library:.*#library: /config/library.db#' \
		.junk/config.yaml > tmp/config.yaml
	cp .junk/beets.db tmp/library.db
	docker run --rm -p 8080:8080 \
		-v "$PWD/tmp:/config" \
		-v "$PWD/tmp/watch:/watch" \
		-v "$PWD/tmp/music:/music" \
		beetdrop

# test beet inside the container against the local beets db
docker-test: docker-build
	#!/usr/bin/env sh
	set -eu
	d=$(mktemp -d)
	trap 'rm -rf "$d"' exit
	mkdir -p "$d/watch" "$d/music"
	sed -e 's#^directory:.*#directory: /music#' \
		-e 's#^library:.*#library: /config/library.db#' \
		.junk/config.yaml > "$d/config.yaml"
	cp .junk/beets.db "$d/library.db"
	docker run --rm -v "$d:/config" --entrypoint beet beetdrop version
	docker run --rm -v "$d:/config" --entrypoint beet beetdrop stats
