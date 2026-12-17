build:
	go build -o bin/hexlet-go-crawler ./cmd/hexlet-go-crawler
test:
	go test -cover ./...
run:
	go run ./cmd/hexlet-go-crawler $(URL)