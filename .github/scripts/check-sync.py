"""Validate the staged artifact on the publishing runner before committing."""
import json
import subprocess
from collections import Counter


def git(*args):
    return subprocess.check_output(["git", *args]).decode()


def read(ref, file):
    return json.loads(git("show", f"{ref}:{file}"))


def inventory(ref):
    index = read(ref, "data/index.json")
    counts = Counter(c["collection"] for c in index["conjectures"])
    outputs = set(read(ref, "data/manifest.json"))
    if not {"README.md", "findings.md"} <= outputs:
        raise SystemExit("Missing top-level catalog outputs.")
    if counts.keys() - {c["id"] for c in index["collections"]}:
        raise SystemExit("Unknown collection in the index.")
    for file in outputs:
        top = file.split("/")[0].lower()
        if top.startswith(".") or top in {"cmd", "internal", "sync.md", "data"}:
            raise SystemExit(f"Protected path in inventory: {file}")
        if not file.endswith((".md", ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif")):
            raise SystemExit(f"Unexpected output: {file}")
    for catalog in index["collections"]:
        prefix = catalog["body"]["address"] + "/"
        articles = sum(
            path.startswith(prefix) and path.count("/") == 3 and path.endswith("/README.md")
            for path in outputs
        )
        if articles != counts[catalog["id"]]:
            raise SystemExit(f"Article count mismatch for {prefix}")
    sources = {"data/index.json", "data/manifest.json", "data/pages/meta.json"}
    for page in read(ref, "data/pages/meta.json")["pages"]:
        sources.add(f"data/pages/{page or 'index'}.html")
    for entry in index["conjectures"]:
        for v in entry["versions"]:
            version = v.get("stored") or v["version"]
            path = v.get("path") or f"c/{entry['id']}/v{version}/page.json"
            sources.add("data/" + path)
    return counts.keys(), outputs | sources


before, old = inventory("HEAD")
after, new = inventory("")  # :path reads the index, not the working tree.
if not after or before - after:
    raise SystemExit("A populated catalog would disappear. Review and apply manually.")

tracked = set(git("ls-tree", "-rz", "--name-only", "HEAD").split("\0"))
staged = {}
for record in git("ls-files", "--stage", "-z").split("\0"):
    if record:
        info, name = record.split("\t", 1)
        staged[name] = info.split()[0]

for file in new:
    if staged.get(file) != "100644":
        raise SystemExit(f"Expected a regular staged file: {file}")
    if file in tracked and file not in old:
        raise SystemExit(f"Cannot claim a previously unowned file: {file}")

for file in git("diff", "--cached", "--no-renames", "--name-only", "-z").split("\0"):
    if file and file not in (new if file in staged else old):
        raise SystemExit(f"Change outside the mirror: {file}")

if (old - new) & staged.keys():
    raise SystemExit("Retired files remain in the staged mirror.")
