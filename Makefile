BIN      := nosleep.exe
DIST     := dist
LDFLAGS  := -H=windowsgui -s -w
# destino no Windows quando rodando no WSL
INSTALL  ?= /mnt/c/Users/$(shell cmd.exe /c 'echo %USERNAME%' 2>/dev/null | tr -d '\r')/AppData/Local/Programs/nosleep

.PHONY: all test vet build install clean

all: test build

test:
	go test ./...

vet:
	go vet ./...
	GOOS=windows go vet ./...

build: vet
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$(BIN) .

# instala no Windows a partir do WSL (pare o processo antes: Stop-Process -Name nosleep)
install: build
	mkdir -p "$(INSTALL)"
	cp $(DIST)/$(BIN) "$(INSTALL)/$(BIN)"

clean:
	rm -rf $(DIST)
