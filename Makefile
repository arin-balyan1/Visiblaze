.PHONY: build clean

APP_NAME=visblaze-agent

build:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/$(APP_NAME) ./cmd/agent

build-windows:
	@echo "Building for Windows..."
	go build -o bin/$(APP_NAME).exe ./cmd/agent

clean:
	rm -rf bin/
