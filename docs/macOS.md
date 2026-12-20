# macOS desktop preview

The Electron editor starts the Go daemon. SDL handles gamepads. Profiles, macros, the mapping engine and the output arbiter are shared with Windows. CoreGraphics sends keyboard, pointer and wheel events. In a shortcut, Win means Command and Alt means Option. Recording only sees keys delivered to the focused editor. System-reserved shortcuts may require manual entry.

## Build on a Mac

Install Xcode command line tools, Go matching daemon/go.mod, Node and npm. From the project root, run `(cd app && npm ci)`, then `app/scripts/build-mac.sh --dev` for a dry run. The script verifies the SDL 3.4.16 disk image before mounting it.

For a local bundle run `PADMATE_SIGN_IDENTITY="Your code signing identity" app/scripts/build-mac.sh`. Use the same keychain identity for every build. The default name is Padmate Local Development. Copy the resulting Padmate.app from dist/macos to a fixed location. The bundle is for local use and has no notarization or automatic updater.

The installed application enables output. Grant Accessibility on first launch and restart if needed. Closing the editor leaves mapping active. To stop the service, close the editor and run `~/Applications/Padmate.app/Contents/Resources/bin/padmatectl quit` (adjust the path if installed elsewhere).

## Verification and scope

Run `(cd daemon && go test ./... && go vet ./...)` and `(cd app && npm run typecheck && npm test -- --exclude '**/updater-electron.test.ts')`. The excluded suite exercises the Windows installer feed. In dry run, check hotplug, both sticks, triggers, bindings and profile changes. Check releases on unplug, pause, lock and wake before relying on a real profile.

Use the Padmate menu bar item to pause, resume, release keys or stop the daemon. The app picker reads application bundles and matches executable names. The installed UI can request login startup from System Settings. The Windows installer and update feed are outside this preview. The Joy-Con 2 Bluetooth transport and optical motion are separate changes. SDL recognition alone does not establish Switch 2 Pro support.

## Shortcuts and dragging

When an app already owns a shortcut, open the button’s shortcut editor and select **Choose shortcut manually**. For Left Option+V, select Option, choose Left Option and V, then **Apply shortcut**. The profile stores LAlt+V for Left Option and RAlt+V for Right Option. Choose **Once** to toggle a dictation app or **Sync** for push-to-talk. The target app may ignore simulated key events. Check the binding outside Padmate, where output is enabled.

For dragging, choose the left mouse button and **Hold to drag**. Hold the mapped button while moving a stick configured for mouse movement, then release to drop.
