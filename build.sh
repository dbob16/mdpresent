pnpm --dir frontend build
go build -o build/mdpresent -ldflags="-w -s" ./cmd

if [ -x "$(command -v upx)" ]; then
  upx build/mdpresent
fi
