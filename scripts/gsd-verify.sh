#!/usr/bin/env bash
# Gate de sessão: GSD Core + Ponytail + configuração REA + knowledge graph.
set -euo pipefail
cd "$(dirname "$0")/.."
FAIL=0
ok()   { echo "  ✓ $1"; }
bad()  { echo "  ✗ $1"; FAIL=1; }

CORE_VER=$(node -e "console.log(require('./.gsd/versions.json').gsd_core)")
PONYTAIL_VER=$(node -e "console.log(require('./.gsd/versions.json').ponytail)")
PONYTAIL_REPO=$(node -e "console.log(require('./.gsd/versions.json').ponytail_repo)")
REA_VER=$(node -e "console.log(require('./.gsd/versions.json').rea)")
REA_REPO=$(node -e "console.log(require('./.gsd/versions.json').rea_repo)")
REA_NODE_MIN=$(node -e "console.log(require('./.gsd/versions.json').rea_node_min)")
PONYTAIL_DIR=".claude/plugins/ponytail"

echo "== Fundação GSD Core + Ponytail + REA =="

# 1. Versioned workspace rules and continuity.
[ -f .gsd/GSD.md ] && ok ".gsd/GSD.md (regras + continuidade)" || bad ".gsd/GSD.md ausente"
[ -f .gsd/ROADMAP.md ] && ok ".gsd/ROADMAP.md (matriz OpenGSD)" || bad ".gsd/ROADMAP.md ausente"
[ -f .gsd/STATE.md ] && ok ".gsd/STATE.md (memória)" || bad ".gsd/STATE.md ausente"
[ -f .gsd/ORCHESTRATION.md ] && ok ".gsd/ORCHESTRATION.md (anexo)" || bad ".gsd/ORCHESTRATION.md ausente"
[ -f .gsd/versions.json ] && ok ".gsd/versions.json (versões pinadas)" || bad ".gsd/versions.json ausente"
[ -f .gsd/knowledge/README.md ] && ok ".gsd/knowledge/README.md (conhecimento)" || bad ".gsd/knowledge/README.md ausente"

# 2. GSD Core runtime.
if [ -f .claude/gsd-core/VERSION ] && grep -q "$CORE_VER" .claude/gsd-core/VERSION; then
  ok "GSD Core instalado (.claude/gsd-core/VERSION = $CORE_VER)"
else
  bad "GSD Core $CORE_VER ausente/incompatível — rode: scripts/gsd-install.sh"
fi

# 3. Upstream Ponytail checkout and all plugin assets.
if [ -d "$PONYTAIL_DIR/.git" ]; then
  ACTUAL_VER=$(node -e "console.log(require('./$PONYTAIL_DIR/package.json').version)" 2>/dev/null || echo missing)
  ACTUAL_TAG=$(git -C "$PONYTAIL_DIR" describe --tags --exact-match 2>/dev/null || echo untagged)
  ACTUAL_REPO=$(git -C "$PONYTAIL_DIR" remote get-url origin 2>/dev/null || echo missing)
  [ "$ACTUAL_REPO" = "$PONYTAIL_REPO" ] && ok "Ponytail origin $ACTUAL_REPO" || bad "Ponytail origin '$ACTUAL_REPO', esperado '$PONYTAIL_REPO'"
  [ "$ACTUAL_VER" = "$PONYTAIL_VER" ] && ok "Ponytail upstream package version $ACTUAL_VER" || bad "Ponytail package version '$ACTUAL_VER', esperado '$PONYTAIL_VER'"
  [ "$ACTUAL_TAG" = "v$PONYTAIL_VER" ] && ok "Ponytail checkout pinado em $ACTUAL_TAG" || bad "Ponytail checkout não está na tag v$PONYTAIL_VER"
  for s in ponytail ponytail-review ponytail-audit ponytail-debt ponytail-gain ponytail-help; do
    [ -f "$PONYTAIL_DIR/skills/$s/SKILL.md" ] && ok "Ponytail upstream skill: $s" || bad "Ponytail skill ausente: $s"
  done
  if node - "$PONYTAIL_DIR" "$PONYTAIL_VER" <<'NODE'
const fs = require('node:fs');
const path = require('node:path');
const [root, expected] = process.argv.slice(2);
try {
  const plugin = JSON.parse(fs.readFileSync(path.join(root, '.claude-plugin/plugin.json'), 'utf8'));
  const marketplace = JSON.parse(fs.readFileSync(path.join(root, '.claude-plugin/marketplace.json'), 'utf8'));
  process.exit(plugin.name === 'ponytail' && plugin.version === expected &&
    marketplace.name === 'ponytail' && marketplace.plugins?.some(p => p.name === 'ponytail') ? 0 : 1);
} catch {
  process.exit(1);
}
NODE
  then
    ok "Manifests Claude plugin/marketplace correspondem a $PONYTAIL_VER"
  else
    bad "Manifests Claude plugin/marketplace ausentes ou incompatíveis"
  fi
else
  bad "Clone Ponytail ausente — rode: scripts/gsd-install.sh"
fi

# 4. Workspace activation points Claude Code at the local clone.
if node - <<'NODE'
const fs = require('node:fs');
try {
  const settings = JSON.parse(fs.readFileSync('.claude/settings.json', 'utf8'));
  const market = settings.extraKnownMarketplaces?.ponytail;
  process.exit(
    market?.source?.source === 'directory' &&
    market.source.path === './.claude/plugins/ponytail' &&
    settings.enabledPlugins?.['ponytail@ponytail'] === true ? 0 : 1
  );
} catch {
  process.exit(1);
}
NODE
then
  ok "Claude Code workspace habilita ponytail@ponytail do clone local"
else
  bad ".claude/settings.json não configura o marketplace/plugin local"
fi

if node - "$REA_REPO" <<'NODE'
const fs = require('node:fs');
const [repo] = process.argv.slice(2);
try {
  const settings = JSON.parse(fs.readFileSync('.claude/settings.json', 'utf8'));
  const market = settings.extraKnownMarketplaces?.rea;
  process.exit(
    market?.source?.source === 'github' &&
    market.source.repo === repo &&
    settings.enabledPlugins?.['rea@rea'] === true ? 0 : 1
  );
} catch {
  process.exit(1);
}
NODE
then
  ok "REA marketplace GitHub $REA_REPO habilitado; release auditada $REA_VER"
else
  bad ".claude/settings.json não configura REA de $REA_REPO"
fi

CURRENT_NODE=$(node -p "process.versions.node")
if node - "$CURRENT_NODE" "$REA_NODE_MIN" <<'NODE'
const [current, minimum] = process.argv.slice(2).map(v => v.split('.').map(Number));
const newer = current[0] > minimum[0] || (current[0] === minimum[0] &&
  (current[1] > minimum[1] || (current[1] === minimum[1] && current[2] >= minimum[2])));
process.exit(newer ? 0 : 1);
NODE
then
  ok "Node $CURRENT_NODE atende o mínimo REA $REA_NODE_MIN"
else
  echo "  ! Node $CURRENT_NODE abaixo do mínimo REA $REA_NODE_MIN; plugin está configurado, mas MCP pode não iniciar neste host"
fi

for s in ponytail ponytail-review ponytail-audit ponytail-debt ponytail-gain ponytail-help; do
  if [ -e ".claude/skills/$s" ]; then
    bad "Skill duplicada em .claude/skills/$s — remova cópia antiga ou resolva a customização"
  fi
done
[ ! -d .gsd/skills ] && ok "Sem cópia canônica concorrente em .gsd/skills/" || bad "Skills Ponytail ainda vendorizadas em .gsd/skills/"

# 5. Knowledge graph store.
if [ -f .gsd-graph/graph.v1.json ]; then
  ok "GSD Graph sincronizado (.gsd-graph/graph.v1.json)"
else
  bad "GSD Graph NÃO sincronizado — rode: scripts/gsd-graph-sync.sh"
fi

# 6. Interoperability: the repository guide describes both frameworks.
if grep -q "GSD" AGENTS.md && grep -qi "ponytail" AGENTS.md; then
  ok "Interoperabilidade: AGENTS.md referencia GSD + Ponytail plugin (REA documentado)"
else
  bad "Interoperabilidade: AGENTS.md não referencia GSD + Ponytail"
fi

echo
if [ "$FAIL" -eq 0 ]; then
  echo "GATE PASSOU — GSD Core + Ponytail + configuração REA + grafo verificados."
  echo "Nota: o host Claude Code pode pedir aprovação/trust ao ativar hooks do plugin."
  exit 0
else
  echo "GATE FALHOU — rode scripts/gsd-install.sh ou resolva os conflitos listados."
  exit 1
fi
