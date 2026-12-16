set -e
cd "$(dirname "$0")/.."
export GOFLAGS=-buildvcs=false
go test -v ./...
python test_hooks.py
export GOOS=windows GOARCH=amd64
go vet ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o release/ClawdDesk.exe ./src
