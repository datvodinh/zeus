"""Entry point: the daemon starts this over stdio. Scaffold only."""

import sys

from sandbox import __version__


def main() -> int:
    print(f"sandbox sidecar {__version__}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
