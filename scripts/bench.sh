#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> micro benchmarks"
go test -run '^$' -bench . -benchmem ./...

echo "==> wall-clock runs"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o purrfetch .

if command -v hyperfine >/dev/null 2>&1; then
	commands=("purrfetch --stdout")
	command -v fastfetch >/dev/null 2>&1 && commands+=("fastfetch --logo none")
	command -v neofetch >/dev/null 2>&1 && commands+=("neofetch --off")
	hyperfine --warmup 5 "${commands[@]}"
	exit 0
fi

echo "hyperfine not found; timing purrfetch --stdout 20 times"
start=$(date +%s%N)
for _ in $(seq 20); do
	./purrfetch --stdout >/dev/null
done
end=$(date +%s%N)
echo "$(( (end - start) / 20000000 )) ms per run (mean of 20)"
