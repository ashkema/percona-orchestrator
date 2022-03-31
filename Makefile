all:
	mkdir -p build/bin
	go build -mod=vendor -o build/bin/orchestrator go/cmd/orchestrator/main.go
