# Not a UUID, I know. Blame Elgato.
UUID := "ca.michaelabon.logitech-litra-lights"

GO := "go"
GOFLAGS := ""
PLUGIN := UUID + ".sdPlugin"
TARGET := "build/streamdeck-logitech-litra-lights"

set windows-shell := ["powershell.exe", "-c"]

## BUILD


# Never link an external hidapi: binaries tied to the build machine's Homebrew copy
# crashed at launch for every user who didn't have one.
[macos]
build:
    CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
    CGO_LDFLAGS="-static-libgcc" \
    {{ GO }} build \
    -C go \
    {{ GOFLAGS }} \
    -o ../{{ PLUGIN }}/{{ TARGET }}.exe \
    .

    CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
    {{ GO }} build \
    -C go \
    {{ GOFLAGS }} \
    -o ../{{ PLUGIN }}/{{ TARGET }}_arm64 \
    .

# WSL support
[linux]
build:
    CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
    CGO_LDFLAGS="-static-libgcc" \
    {{ GO }} build \
    -C go \
    {{ GOFLAGS }} \
    -o ../{{ PLUGIN }}/{{ TARGET }}.exe\
    .

    # Create dummy macOS file
    touch {{ PLUGIN }}/{{ TARGET }} # Stream Deck complains about a missing Mac binary while on Windows. (Why??)

clean:
    rm -f {{ PLUGIN }}/{{ TARGET }}
    rm -f {{ PLUGIN }}/{{ TARGET }}_arm64
    rm -f {{ PLUGIN }}/{{ TARGET }}.exe
    rm -f {{ PLUGIN }}/logs/*

## INSTALL DEV DEPENDENCIES
[windows]
install: _install-submodules _install-go-tools

[macos]
install: _install-submodules _install-go-tools
    brew install mingw-w64

[linux] ## WSL support
install: _install-go-tools
    sudo apt install gcc-mingw-w64

_install-submodules:
    git submodule update --init --recursive
    cd ./go && go mod download

_install-go-tools:
    go install github.com/daixiang0/gci@latest
    go install mvdan.cc/gofumpt@latest
    go install github.com/segmentio/golines@latest


## LINK
## You only need to do this one time.
## It connects your output directory to your Stream Deck


[macos]
link:
    ln -s \
        "{{ justfile_directory() }}/{{ PLUGIN }}" \
        "$HOME/Library/Application Support/com.elgato.StreamDeck/Plugins"

[windows]
link:
    mklink /D "%AppData%\Elgato\StreamDeck\Plugins\{{ PLUGIN }}" "{{ justfile_directory() }}/{{ PLUGIN }}"

[macos]
unlink:
    unlink "$HOME/Library/Application Support/com.elgato.StreamDeck/Plugins/{{ PLUGIN }}"


## TEST
## Run unit tests


test:
    go test -C go ./...


## LINT
## Ensure that all the files are formatted correctly.


[windows]
lint:
    cd go && golangci-lint run

[macos, linux]
lint:
    cd go && golangci-lint run
    find ./go ./{{ PLUGIN }}/icons -type f -name '*.svg' -exec xmllint --pretty 2 --output '{}' '{}' \;


## DEBUG & RESTART
## Useful for local development

[macos]
debug:
    open "http://localhost:23654/"

[windows]
debug:
    start "" "http://localhost:23654/"

start:
    npx streamdeck restart {{ UUID }}
restart: start


## PACKAGE


_node-deps:
    npm ci --no-audit --no-fund

validate: _node-deps
    cd "{{ PLUGIN }}" && npx streamdeck validate

## Fail if a built binary needs a library that doesn't ship with the OS
[macos]
check-deps: _check-deps-windows
    #!/usr/bin/env bash
    set -euo pipefail
    bad=$(otool -L "{{ PLUGIN }}/{{ TARGET }}_arm64" | tail -n +2 | awk '{print $1}' \
      | grep -vE '^(/System/Library/|/usr/lib/)' || true)
    if [ -n "$bad" ]; then
      echo "macOS binary links non-system libraries:"; echo "$bad"; exit 1
    fi
    echo "macOS binary: system libraries only"

[linux]
check-deps: _check-deps-windows

_check-deps-windows:
    #!/usr/bin/env bash
    set -euo pipefail
    bad=$(x86_64-w64-mingw32-objdump -p "{{ PLUGIN }}/{{ TARGET }}.exe" | awk '/DLL Name:/ {print $3}' \
      | grep -viE '^(kernel32\.dll|api-ms-win-crt-.*\.dll)$' || true)
    if [ -n "$bad" ]; then
      echo "Windows binary imports non-system DLLs:"; echo "$bad"; exit 1
    fi
    echo "Windows binary: system DLLs only"

## Package the plugin for distribution to Elgato
package: build check-deps _node-deps
    mkdir -p build
    npx streamdeck pack -f -o build/ {{ PLUGIN }}
    # The packer strips manifest.json's final newline; restore it so packaging leaves the tree clean.
    [ -z "$(tail -c1 {{ PLUGIN }}/manifest.json)" ] || echo >> {{ PLUGIN }}/manifest.json


## LOGS


[macos]
logs-streamdeck:
  cd "$HOME/Library/Logs/ElgatoStreamDeck" && cat $(ls -ltr | awk '{print $9}')

[windows]
logs-streamdeck:
  cd "%appdata%\Elgato\StreamDeck\logs\"


## VERSIONING


bump version:
  yq --inplace --prettyPrint --output-format json '.Version = "{{ version }}"' {{ PLUGIN }}/manifest.json
