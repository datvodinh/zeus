set -e
mkdir -p Lab.app/Contents/MacOS
xcrun swiftc -swift-version 5 -parse-as-library -target arm64-apple-macos26.0 apps/apple/Lab/lab.swift apps/apple/Lab/MacFullScreen.swift -o Lab.app/Contents/MacOS/Lab
cat > Lab.app/Contents/Info.plist <<'P'
<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>lab.titlebar</string><key>CFBundleExecutable</key><string>Lab</string><key>CFBundlePackageType</key><string>APPL</string><key>NSHighResolutionCapable</key><true/></dict></plist>
P
for m in fullreal; do echo "##### $m"; ( screencapture -x -v -V 28 film-$m.mov 2>/dev/null & ) ; MODE=$m ./Lab.app/Contents/MacOS/Lab -ApplePersistenceIgnoreState YES & p=$!; ( sleep 45; kill $p 2>/dev/null ) & wait $p || true; sleep 10; done
