#!/usr/bin/env bash
# Instala GSD Core + GSD Graph + Ponytail (softskill) neste workspace. Idempotente.
set -euo pipefail
cd "$(dirname "$0")/.."

CORE_VER=$(node -e "console.log(require('./.gsd/versions.json').gsd_core)")
GRAPH_VER=$(node -e "console.log(require('./.gsd/versions.json').gsd_graph)")

echo "==> GSD Core $CORE_VER (local, claude, profile=core)"
if [ -f .claude/gsd-core/VERSION ] && grep -q "$CORE_VER" .claude/gsd-core/VERSION; then
  echo "    já instalado ($CORE_VER) — pulando"
else
  npx -y "@opengsd/gsd-core@$CORE_VER" --local --claude --profile=core
fi

echo "==> GSD Graph $GRAPH_VER (sync)"
npx -y "@opengsd/gsd-graph@$GRAPH_VER" sync --json >/dev/null
echo "    grafo sincronizado (.gsd-graph/graph.v1.json)"

echo "==> Ponytail (softskill -> .claude/skills/)"
mkdir -p .claude/skills
for s in ponytail ponytail-review ponytail-audit ponytail-debt ponytail-gain ponytail-help; do
  rm -rf ".claude/skills/$s"
  cp -r ".gsd/skills/$s" ".claude/skills/$s"
done
echo "    6 skills copiadas de .gsd/skills/ para .claude/skills/"

echo "==> Verificação"
./scripts/gsd-verify.sh
