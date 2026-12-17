#!/usr/bin/env bash
# Print one part of the e2e/go suite as ./<folder> names on a line. Usage: parts.sh <part> <parts> [e2e/go folder]
# Packages are dealt longest first by the seconds in e2e/go/parts.txt, each to the part with the least so far.
# A package the file does not name counts as 60 seconds, so a new one is never left out.
set -euo pipefail
usage="usage: parts.sh <part> <parts> [the e2e/go folder]"
part="${1:?$usage}"
parts="${2:?$usage}"
dir="${3:-$(cd "$(dirname "$0")/../../e2e/go" && pwd)}"
case "$part$parts" in *[!0-9]*) echo "$usage" >&2 && exit 2 ;; esac
if [ "$part" -lt 1 ] || [ "$part" -gt "$parts" ]; then echo "part $part is not one of 1 to $parts" >&2 && exit 2; fi
cd "$dir"
find . -name '*_test.go' | sed -E 's|^\./||; s|/?[^/]*$||; s|^$|.|' | sort -u |
  awk -v file=parts.txt '
    BEGIN { while ((getline line < file) > 0) { n = split(line, a, " "); if (n >= 2 && a[1] !~ /^#/) w[a[1]] = a[2] } }
    NF { print (($1 in w) ? w[$1] : 60), $1 }' |
  sort -k1,1nr -k2,2 |
  awk -v part="$part" -v parts="$parts" '
    { best = 1; for (i = 2; i <= parts; i++) if (load[i] + 0 < load[best] + 0) best = i
      load[best] += $1; if (best == part) out = out " ./" $2 }
    END { print substr(out, 2) }'
