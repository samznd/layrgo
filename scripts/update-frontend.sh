#!/usr/bin/env bash
# Moves the packages of the frontend templates to their latest versions, keeping
# them pinned exactly, with their lockfiles: the websites (files/frontend-vite
# and files/frontend-next), the dashboards (files/dashboard-vite and
# files/dashboard-next), and the monorepo (files/monorepo/root), whose catalog
# gets the same versions, and the latest Nx. It prints what changed, as
# Markdown, for a pull request. It doesn't test anything: run the full-stack
# integration test afterwards (the frontend-updates workflow does).
#
# Usage: scripts/update-frontend.sh > summary.md
set -euo pipefail
cd "$(dirname "$0")/.."

# Packages that can't move to their newest major version yet, each with the
# range it stays in and why. They still move to the newest version in that
# range. Take one off the list once the reason no longer holds.
HELD=(
  # typescript-eslint, eslint-config-next and openapi-typescript support only
  # TypeScript 5 (create-next-app uses ^5 too).
  "typescript@^5"
  # Matches the Node.js projects run on: engines says >=22.12.
  "@types/node@^22"
)

excludes=()
for held in "${HELD[@]}"; do excludes+=("!${held%@*}"); done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

echo "| Frontend | Package | From | To |"
echo "|---|---|---|---|"
for frontend in frontend-vite frontend-next dashboard-vite dashboard-next; do
  dir="internal/fullstack/files/$frontend"
  mkdir -p "$work/$frontend"
  sed 's/\[% \.Name %\]/layrgo-update/' "$dir/package.json.tmpl" >"$work/$frontend/package.json"
  cp "$dir/pnpm-lock.yaml.tmpl" "$work/$frontend/pnpm-lock.yaml"
  # A dashboard uses its website's pnpm settings.
  cp "internal/fullstack/files/frontend-${frontend#*-}/pnpm-workspace.yaml.tmpl" "$work/$frontend/pnpm-workspace.yaml"
  cp "$work/$frontend/package.json" "$work/$frontend/before.json"
  cp "$work/$frontend/pnpm-lock.yaml" "$work/$frontend/before.yaml"

  (
    cd "$work/$frontend"
    pnpm update --latest --lockfile-only "${excludes[@]}" >&2
    pnpm update --lockfile-only "${HELD[@]}" >&2
    # That leaves the range in package.json. Pin the version it chose.
    pnpm list --lockfile-only --depth 0 --json >resolved.json
    node -e '
      const fs = require("fs");
      const pkg = JSON.parse(fs.readFileSync("package.json", "utf8"));
      const [resolved] = JSON.parse(fs.readFileSync("resolved.json", "utf8"));
      for (const kind of ["dependencies", "devDependencies"]) {
        for (const name of Object.keys(pkg[kind])) {
          const version = resolved[kind]?.[name]?.version;
          if (!/^\d+\.\d+\.\d+/.test(version ?? "")) {
            throw new Error(`no exact version for ${name}: ${version}`);
          }
          pkg[kind][name] = version;
        }
      }
      fs.writeFileSync("package.json", JSON.stringify(pkg, null, 2) + "\n");
    '
    pnpm install --lockfile-only >&2
    pnpm install --lockfile-only --frozen-lockfile >&2
  )

  sed 's/"name": "layrgo-update-frontend"/"name": "[% .Name %]-frontend"/' \
    "$work/$frontend/package.json" >"$dir/package.json.tmpl"
  cp "$work/$frontend/pnpm-lock.yaml" "$dir/pnpm-lock.yaml.tmpl"

  node -e '
    const [before, after, frontend] = process.argv.slice(1);
    const read = (f) => { const p = require(f); return { ...p.dependencies, ...p.devDependencies }; };
    const a = read(before), b = read(after);
    for (const name of Object.keys(b).sort()) {
      if (a[name] !== b[name]) console.log(`| ${frontend} | \`${name}\` | ${a[name] ?? "new"} | ${b[name]} |`);
    }
  ' "$work/$frontend/before.json" "$work/$frontend/package.json" "$frontend"
  if cmp -s "$work/$frontend/before.json" "$work/$frontend/package.json" &&
    ! cmp -s "$work/$frontend/before.yaml" "$work/$frontend/pnpm-lock.yaml"; then
    echo "| $frontend | (indirect dependencies) | | newer versions in pnpm-lock.yaml |"
  fi
done

# The monorepo: the versions above and the latest Nx, which only it has, in its
# catalog, and a lockfile made for every kind of app.
root="internal/fullstack/files/monorepo/root"
nx_before=$(sed -n 's/^  nx: \([0-9].*\)$/\1/p' "$root/pnpm-workspace.yaml.tmpl")
nx=$(cd "$work" && pnpm view nx version)
if ! [[ "$nx" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "no exact version for nx: $nx" >&2
  exit 1
fi
if [ "$nx" != "$nx_before" ]; then echo "| monorepo | \`nx\` | $nx_before | $nx |"; fi
node -e '
  const fs = require("fs");
  const [workspace, nx, ...packages] = process.argv.slice(1);
  const versions = { nx };
  for (const file of packages) {
    const pkg = JSON.parse(fs.readFileSync(file, "utf8"));
    Object.assign(versions, pkg.dependencies, pkg.devDependencies);
  }
  const [before, rest] = fs.readFileSync(workspace, "utf8").split("\ncatalog:\n");
  const end = rest.indexOf("\n\n");
  const catalog = rest.slice(0, end).split("\n").map((line) => {
    const name = line.slice(0, line.lastIndexOf(": ")).trim().replaceAll("\"", "");
    if (!versions[name]) throw new Error(`${name} is in the catalog, and no frontend has it`);
    return line.slice(0, line.lastIndexOf(": ") + 2) + versions[name];
  });
  fs.writeFileSync(workspace, before + "\ncatalog:\n" + catalog.join("\n") + rest.slice(end));
' "$root/pnpm-workspace.yaml.tmpl" "$nx" "$work"/*/package.json

mkdir "$work/monorepo"
go run ./internal/fullstack/lockworkspace "$work/monorepo"
cp "$root/pnpm-lock.yaml.tmpl" "$work/monorepo/pnpm-lock.yaml"
(
  cd "$work/monorepo"
  pnpm install --lockfile-only --no-frozen-lockfile >&2
  # The versions are exact, so this moves only the packages they bring.
  pnpm update --recursive --lockfile-only >&2
  pnpm install --lockfile-only --frozen-lockfile >&2
)
if ! cmp -s "$root/pnpm-lock.yaml.tmpl" "$work/monorepo/pnpm-lock.yaml"; then
  cp "$work/monorepo/pnpm-lock.yaml" "$root/pnpm-lock.yaml.tmpl"
  echo "| monorepo | (its catalog and lockfile) | | the versions above |"
fi
