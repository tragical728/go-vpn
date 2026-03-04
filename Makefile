build-server:
	go build -o server ./cmd/server

build-client:
	go build -o client ./cmd/client

run-server:
	sudo ./bin/server

run-client:
	sudo ./bin/client