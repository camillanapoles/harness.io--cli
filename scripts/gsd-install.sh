#!/usr/bin/env bash
# Instala GSD Core + GSD Graph e ativa o Ponytail upstream como plugin de projeto.
set -euo pipefail
cd "$(dirname "$0")/.."

CORE_VER=$(node -e "console.log(require('./.gsd/versions.json').gsd_core)")
GRAPH_VER=$(node -e "console.log(require('./.gsd/versions.json').gsd_graph)")
PONYTAIL_VER=$(node -e "console.log(require('./.gsd/versions.json').ponytail)")
PONYTAIL_REPO=$(node -e "console.log(require('./.gsd/versions.json').ponytail_repo)")
PONYTAIL_TAG="v$PONYTAIL_VER"
PONYTAIL_DIR=".claude/plugins/ponytail"

echo "==> GSD Core $CORE_VER (local, claude, profile=core)"
if [ -f .claude/gsd-core/VERSION ] && grep -q "$CORE_VER" .claude/gsd-core/VERSION; then
  echo "    já instalado ($CORE_VER) — pulando"
else
  npx -y "@opengsd/gsd-core@$CORE_VER" --local --claude --profile=core
fi

echo "==> GSD Graph $GRAPH_VER (sync)"
npx -y "@opengsd/gsd-graph@$GRAPH_VER" sync --json >/dev/null
echo "    grafo sincronizado (.gsd-graph/graph.v1.json)"

echo "==> Ponytail $PONYTAIL_VER (clone upstream -> $PONYTAIL_DIR)"
mkdir -p .claude/plugins
if [ -d "$PONYTAIL_DIR/.git" ]; then
  REMOTE_URL=$(git -C "$PONYTAIL_DIR" remote get-url origin)
  if [ "$REMOTE_URL" != "$PONYTAIL_REPO" ]; then
    echo "ERRO: origem inesperada em $PONYTAIL_DIR: $REMOTE_URL" >&2
    exit 1
  fi
  if [ -n "$(git -C "$PONYTAIL_DIR" status --porcelain)" ]; then
    echo "ERRO: $PONYTAIL_DIR tem alterações locais; preserve/revise-as antes de atualizar." >&2
    exit 1
  fi
  if ! git -C "$PONYTAIL_DIR" rev-parse --verify "refs/tags/$PONYTAIL_TAG" >/dev/null 2>&1; then
    git -C "$PONYTAIL_DIR" fetch --depth 1 origin "refs/tags/$PONYTAIL_TAG:refs/tags/$PONYTAIL_TAG"
  fi
  git -C "$PONYTAIL_DIR" checkout --detach "$PONYTAIL_TAG"
elif [ -e "$PONYTAIL_DIR" ]; then
  echo "ERRO: $PONYTAIL_DIR existe e não é um clone Git do Ponytail; não vou sobrescrever." >&2
  exit 1
else
  git clone --depth 1 --branch "$PONYTAIL_TAG" "$PONYTAIL_REPO" "$PONYTAIL_DIR"
fi

node - "$PONYTAIL_DIR" "$PONYTAIL_VER" <<'NODE'
const fs = require('node:fs');
const path = require('node:path');
const [root, expected] = process.argv.slice(2);
const pkg = JSON.parse(fs.readFileSync(path.join(root, 'package.json'), 'utf8'));
if (pkg.version !== expected) {
  console.error(`Ponytail version mismatch: expected ${expected}, got ${pkg.version}`);
  process.exit(1);
}
for (const skill of ['ponytail', 'ponytail-review', 'ponytail-audit', 'ponytail-debt', 'ponytail-gain', 'ponytail-help']) {
  if (!fs.existsSync(path.join(root, 'skills', skill, 'SKILL.md'))) {
    console.error(`Ponytail skill missing: ${skill}`);
    process.exit(1);
  }
}
const plugin = JSON.parse(fs.readFileSync(path.join(root, '.claude-plugin', 'plugin.json'), 'utf8'));
const marketplace = JSON.parse(fs.readFileSync(path.join(root, '.claude-plugin', 'marketplace.json'), 'utf8'));
if (plugin.name !== 'ponytail' || plugin.version !== expected ||
    marketplace.name !== 'ponytail' || !marketplace.plugins?.some(p => p.name === 'ponytail')) {
  console.error('Ponytail plugin/marketplace manifest does not match the pinned package');
  process.exit(1);
}
NODE

# Migrate only the prior installer-owned copies. Keep local edits untouched and fail visibly.
for s in ponytail ponytail-review ponytail-audit ponytail-debt ponytail-gain ponytail-help; do
  legacy=".claude/skills/$s"
  if [ -e "$legacy" ]; then
    if diff -qr "$legacy" "$PONYTAIL_DIR/skills/$s" >/dev/null; then
      rm -rf "$legacy"
      echo "    cópia antiga idêntica removida: $legacy"
    else
      echo "ERRO: $legacy difere do upstream; resolva a cópia local antes de ativar o plugin." >&2
      exit 1
    fi
  fi
done
rmdir .claude/skills 2>/dev/null || true

echo "    checkout e seis skills verificados; settings do workspace habilitam o plugin local"
echo "==> Verificação"
./scripts/gsd-verify.sh
