#!/usr/bin/env python3
"""Fails when a built iPhone app uses an API that needs a purpose string its Info.plist lacks (App Store ITMS-90683).

Usage: check.py <App.app | App.ipa | App.xcarchive>

App Store Connect scans every binary in the bundle, including frameworks such as WebRTC, so this does the same: each
Mach-O file is searched for the classes Apple keys on, and checked against the Info.plist of the bundle it ships in.
"""

import plistlib
import sys
import tempfile
import zipfile
from pathlib import Path

NEEDS = {
    b"AVCaptureDevice": ["NSCameraUsageDescription", "NSMicrophoneUsageDescription"],
    b"AVAudioRecorder": ["NSMicrophoneUsageDescription"],
    b"requestRecordPermission": ["NSMicrophoneUsageDescription"],
    b"LAContext": ["NSFaceIDUsageDescription"],
    b"PHPhotoLibrary": ["NSPhotoLibraryUsageDescription"],
    b"CLLocationManager": ["NSLocationWhenInUseUsageDescription"],
    b"CNContactStore": ["NSContactsUsageDescription"],
    b"EKEventStore": ["NSCalendarsFullAccessUsageDescription"],
    b"SFSpeechRecognizer": ["NSSpeechRecognitionUsageDescription"],
    b"CBCentralManager": ["NSBluetoothAlwaysUsageDescription"],
    b"CBPeripheralManager": ["NSBluetoothAlwaysUsageDescription"],
    b"CMMotionActivityManager": ["NSMotionUsageDescription"],
    b"NFCNDEFReaderSession": ["NFCReaderUsageDescription"],
    b"HKHealthStore": ["NSHealthShareUsageDescription"],
    b"ATTrackingManager": ["NSUserTrackingUsageDescription"],
    b"MPMediaLibrary": ["NSAppleMusicUsageDescription"],
}
MACHO = {b"\xcf\xfa\xed\xfe", b"\xce\xfa\xed\xfe", b"\xca\xfe\xba\xbe", b"\xbe\xba\xfe\xca"}


def bundles(root: Path) -> list[Path]:
    found = [p for p in [root, *root.rglob("*")] if p.suffix in (".app", ".appex") and (p / "Info.plist").is_file()]
    return sorted(found, key=lambda p: len(p.parts), reverse=True)


def owner(path: Path, all_bundles: list[Path]) -> Path | None:
    for b in all_bundles:
        if b in path.parents:
            return b
    return None


def check(root: Path) -> list[str]:
    all_bundles = bundles(root)
    if not all_bundles:
        return [f"no .app inside {root}"]
    plists = {b: plistlib.loads((b / "Info.plist").read_bytes()) for b in all_bundles}
    missing: dict[tuple[Path, str], set[str]] = {}
    for f in root.rglob("*"):
        if not f.is_file() or f.is_symlink():
            continue
        with f.open("rb") as fh:
            if fh.read(4) not in MACHO:
                continue
        data = f.read_bytes()
        b = owner(f, all_bundles)
        if b is None:
            continue
        for needle, keys in NEEDS.items():
            if needle in data:
                for k in keys:
                    if not str(plists[b].get(k, "")).strip():
                        missing.setdefault((b, k), set()).add(f"{f.relative_to(b)} uses {needle.decode()}")
    return [
        f"{b.name}: Info.plist needs {k} ({'; '.join(sorted(why))})" for (b, k), why in sorted(missing.items())
    ]


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__.strip(), file=sys.stderr)
        return 2
    target = Path(sys.argv[1])
    with tempfile.TemporaryDirectory() as tmp:
        if target.suffix == ".ipa":
            with zipfile.ZipFile(target) as z:
                z.extractall(tmp)
            target = Path(tmp)
        problems = check(target)
    for p in problems:
        print(f"error: {p}")
    if not problems:
        print("purpose strings: ok")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
