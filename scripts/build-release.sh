#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
tag="${1:?Usage: scripts/build-release.sh vX.Y.Z owner/repo}"
repository="${2:?Usage: scripts/build-release.sh vX.Y.Z owner/repo}"
output="dist/release/$tag"
mkdir -p "$output"

platforms=$(python3 - "$tag" <<'PY'
import json
import re
import sys
from pathlib import Path

manifest = json.loads(Path("manifest.json").read_text())
tag = sys.argv[1]
if not re.fullmatch(r"v\d+\.\d+\.\d+", tag) or tag != "v" + manifest["version"]:
    sys.exit("Release tag must match the version in manifest.json")
for platform in manifest["supported_platforms"]:
    print(f'{platform["os"]}/{platform["arch"]}')
PY
)

while IFS=/ read -r os arch; do
  binary="silo-plugin-fankai-${tag#v}-$os-$arch"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags '-s -w' -o "$output/$binary" .
done <<< "$platforms"

python3 - "$tag" "$repository" "$output" <<'PY'
import hashlib
import json
import sys
from pathlib import Path

tag, repository, output = sys.argv[1:]
directory = Path(output)
repo_url = f"https://github.com/{repository}"
manifest = json.loads(Path("manifest.json").read_text())
manifest.pop("checksum", None)
binaries = {}
checksums = []
for platform in manifest["supported_platforms"]:
    os, arch = platform["os"], platform["arch"]
    filename = f'silo-plugin-fankai-{manifest["version"]}-{os}-{arch}'
    with (directory / filename).open("rb") as binary:
        checksum = hashlib.file_digest(binary, "sha256").hexdigest()
    binaries[f"{os}/{arch}"] = {
        "url": f"{repo_url}/releases/download/{tag}/{filename}",
        "checksum": checksum,
    }
    checksums.append(f"{checksum}  {filename}\n")

index = {"plugins": [{"manifest": manifest, "repo_url": repo_url, "binaries": binaries}]}
(directory / "index.json").write_text(json.dumps(index, ensure_ascii=False, indent=2) + "\n")
(directory / "SHA256SUMS").write_text("".join(checksums))
PY
