all:
	mkdir -p build/bin
	go build -ldflags "-X main.AppVersion=3.1.4.5 -X main.GitCommit=$(git log -1 | head -1 | awk '{print $2}')" -mod=vendor -o build/bin/orchestrator go/cmd/orchestrator/main.go
