# Load environment from .env file
include .env
export

run:
	go run main.go

build-cli:
	go build -o bin/docstore ./cmd/cli

put:
	./bin/docstore put --doc-id "user:123" --body '{"name":"Jonathan","age":30}'

put2:
	./bin/docstore put --doc-id "user:123" --body '{"name":"Jonathan","age":33}'

history:
	./bin/docstore history --doc-id "user:123"

get-at-rev:
	./bin/docstore get-at-rev --doc-id "user:123" --rev 2

get:
	./bin/docstore get --doc-id "user:123"

delete:
	./bin/docstore delete --doc-id "user:123"

# should throw an error.
get2:
	./bin/docstore get --doc-id "user:123"

