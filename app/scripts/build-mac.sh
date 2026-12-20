#!/bin/bash
# Local, host-architecture builds only. No publishing or notarization.
set -euo pipefail
cd "$(dirname "$0")/../.."
root="$PWD"
bin="$root/.cache/ui-bin"
dmg="$root/.cache/mac/sdl.dmg"
mkdir -p "$bin" "$(dirname "$dmg")"
if [[ ! -f "$dmg" ]]; then
  curl -fL --retry 2 https://github.com/libsdl-org/SDL/releases/download/release-3.4.16/SDL3-3.4.16.dmg -o "$dmg.part"
  mv "$dmg.part" "$dmg"
fi
echo "675660a9e457239af615f9e41f788612168d1639b9d2eda2957e8dace26687fd  $dmg" | shasum -a 256 -c -
(
  mount=$(mktemp -d)
  hdiutil attach -readonly -nobrowse -mountpoint "$mount" "$dmg"
  trap 'hdiutil detach "$mount" && rmdir "$mount"' EXIT
  cp "$mount/SDL3.xcframework/macos-arm64_x86_64/SDL3.framework/SDL3" "$bin/libSDL3.dylib"
  cp "$mount/LICENSE.txt" "$bin/SDL3-license.txt"
)
(cd daemon && go build -o "$bin/" ./cmd/padmatectl ./cmd/padmated)
cd app
npm run build
if [[ ${1:-} == --dev ]]; then
  exec node_modules/.bin/electron .
fi
CSC_IDENTITY_AUTO_DISCOVERY=false node_modules/.bin/electron-builder --config electron-builder.mac.yml --mac dir --publish never
bundle="$root/dist/macos/mac$( [[ $(uname -m) == arm64 ]] && printf %s -arm64 || true )/Padmate.app"
identity=${PADMATE_SIGN_IDENTITY:-Padmate Local Development}
for file in padmatectl padmated; do
  codesign --force --timestamp=none --sign "$identity" "$bundle/Contents/Resources/bin/$file"
done
codesign --force --deep --timestamp=none --sign "$identity" "$bundle"
codesign --verify --deep --strict "$bundle"
echo "$bundle"
