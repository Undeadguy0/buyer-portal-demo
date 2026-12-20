#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if ! command -v typst >/dev/null 2>&1; then
  echo "Error: typst is not installed. Install from https://github.com/typst/typst/releases" >&2
  exit 1
fi

echo "Compiling Typst demo invoices..."
typst compile --root . --input data=/templates/data/invoice-full.json templates/invoice.typ public/materials/invoice-demo-full.pdf
typst compile --root . --input data=/templates/data/invoice-paid.json templates/invoice.typ public/materials/invoice-demo-paid.pdf
echo "Done:"
ls -lh public/materials/invoice-demo*.pdf
