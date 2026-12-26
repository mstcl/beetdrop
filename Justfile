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

# build the docker image
docker-build:
	docker build -t beetdrop .
