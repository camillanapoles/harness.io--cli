#!/usr/bin/env bash
# Sincroniza o grafo de conhecimento (docs do repo -> .gsd-graph/graph.v1.json). Offline.
set -euo pipefail
cd "$(dirname "$0")/.."
GRAPH_VER=$(node -e "console.log(require('./.gsd/versions.json').gsd_graph)")
npx -y "@opengsd/gsd-graph@$GRAPH_VER" sync --corpus .gsd --corpus .planning --json
echo "--- status ---"
npx -y "@opengsd/gsd-graph@$GRAPH_VER" status
