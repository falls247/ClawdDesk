set -e
cd "$(dirname "$0")/.."
export GOFLAGS=-buildvcs=false
go test -v ./...
python test_hooks.py
export GOOS=windows GOARCH=amd64
go vet ./...
VERSION="${CLAWD_VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
go build -trimpath -ldflags="-H windowsgui -s -w -X main.version=$VERSION" -o release/ClawdDesk.exe ./src
