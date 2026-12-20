#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

npm test
VITE_BASE=/buyer-portal-demo/ npm run build

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

cp -r dist/. "$TMP_DIR/"
touch "$TMP_DIR/.nojekyll"

cd "$TMP_DIR"
git init -b gh-pages
git config user.name "Undeadguy0"
git config user.email "Undeadguy0@users.noreply.github.com"
git add -A
git commit -m "chore: deploy GitHub Pages"
git push -f "$(git -C "$ROOT_DIR" remote get-url origin)" gh-pages:gh-pages
echo "Deployed dist/ to gh-pages branch."
