#!/bin/sh
# Builds "ugitgo QA.app" (bundle id dev.misswell.ugitgo.qa) from the working tree,
# with its own HOME, so testing never touches the installed app or its settings.
# Usage: scripts/qa/make-app.sh QA_DIR
# Needs the development bundle once: run `make dev` and close it.
set -e
[ -n "$1" ] || { echo "usage: $0 QA_DIR" >&2; exit 2; }
repo=$(cd "$(dirname "$0")/../.." && pwd)
dev="$repo/.mygo/dev/darwin-arm64/ugitgo Dev.app"
[ -d "$dev" ] || { echo "missing $dev: run 'make dev' once first" >&2; exit 1; }
mkdir -p "$1/home/Library/Application Support/ugitgo"
qa=$(cd "$1" && pwd)
app="$qa/ugitgo QA.app"
if [ ! -d "$app" ]; then
	cp -R "$dev" "$app"
	mv "$app/Contents/MacOS/ugitgo Dev" "$app/Contents/MacOS/ugitgoQA"
	plist="$app/Contents/Info.plist"
	plutil -replace CFBundleExecutable -string ugitgoQA "$plist"
	plutil -replace CFBundleIdentifier -string dev.misswell.ugitgo.qa "$plist"
	plutil -replace CFBundleName -string "ugitgo QA" "$plist"
	plutil -replace CFBundleDisplayName -string "ugitgo QA" "$plist"
	plutil -remove CFBundleDocumentTypes "$plist" 2>/dev/null || true
fi
(cd "$repo" && go build -o "$app/Contents/MacOS/ugitgoQA" ./cmd/lazygitGo)
codesign --force --deep -s - "$app"
settings="$qa/home/Library/Application Support/ugitgo/settings.json"
# The safety journal is off by default; most recovery checks need it on.
[ -f "$settings" ] || printf '{"enableSafetyJournal": true}\n' >"$settings"
[ -f "$qa/home/.gitconfig" ] || printf '[user]\n\tname = QA Tester\n\temail = qa@example.invalid\n' >"$qa/home/.gitconfig"
mkdir -p "$qa/home/.config/jj"
[ -f "$qa/home/.config/jj/config.toml" ] || printf '[user]\nname = "QA Tester"\nemail = "qa@example.invalid"\n' >"$qa/home/.config/jj/config.toml"
echo "run: open -n --env HOME=\"$qa/home\" \"$app\" --args REPO_DIR"
