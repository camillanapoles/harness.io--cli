#!/usr/bin/env bash
# Gate de sessão: GSD + Ponytail presentes e interoperáveis. Exit 1 se faltar qualquer um.
set -u
cd "$(dirname "$0")/.."
FAIL=0
ok()   { echo "  ✓ $1"; }
bad()  { echo "  ✗ $1"; FAIL=1; }

echo "== Fundação GSD + Ponytail =="

# 1. Fundação commitada (.gsd/)
[ -f .gsd/GSD.md ] && ok ".gsd/GSD.md (regras + continuidade)" || bad ".gsd/GSD.md ausente"
[ -f .gsd/ROADMAP.md ] && ok ".gsd/ROADMAP.md (matriz OpenGSD)" || bad ".gsd/ROADMAP.md ausente"
[ -f .gsd/STATE.md ] && ok ".gsd/STATE.md (memória)" || bad ".gsd/STATE.md ausente"
[ -f .gsd/ORCHESTRATION.md ] && ok ".gsd/ORCHESTRATION.md (anexo)" || bad ".gsd/ORCHESTRATION.md ausente"
[ -f .gsd/versions.json ] && ok ".gsd/versions.json (versões pinadas)" || bad ".gsd/versions.json ausente"
[ -f .gsd/knowledge/README.md ] && ok ".gsd/knowledge/README.md (conhecimento)" || bad ".gsd/knowledge/README.md ausente"

# 2. GSD Core instalado (runtime local)
if [ -f .claude/gsd-core/VERSION ]; then
  ok "GSD Core instalado (.claude/gsd-core/VERSION = $(cat .claude/gsd-core/VERSION))"
else
  bad "GSD Core NÃO instalado — rode: npx @opengsd/gsd-core --local --claude --profile=core"
fi

# 3. GSD Graph (store)
if [ -f .gsd-graph/graph.v1.json ]; then
  ok "GSD Graph sincronizado (.gsd-graph/graph.v1.json)"
else
  bad "GSD Graph NÃO sincronizado — rode: scripts/gsd-graph-sync.sh"
fi

# 4. Ponytail (canônico + runtime)
for s in ponytail ponytail-review ponytail-audit ponytail-debt ponytail-gain ponytail-help; do
  [ -f ".gsd/skills/$s/SKILL.md" ] && ok "Ponytail canônico: $s" || bad "Ponytail canônico ausente: $s"
done
[ -f .claude/skills/ponytail/SKILL.md ] && ok "Ponytail ativo: .claude/skills/ponytail/SKILL.md" || bad "Ponytail NÃO ativo — rode: scripts/gsd-install.sh"

# 5. Interoperabilidade: AGENTS.md referencia os dois
if grep -q "GSD" AGENTS.md && grep -qi "ponytail" AGENTS.md; then
  ok "Interoperabilidade: AGENTS.md referencia GSD + Ponytail"
else
  bad "Interoperabilidade: AGENTS.md não referencia GSD + Ponytail"
fi

echo
if [ "$FAIL" -eq 0 ]; then
  echo "GATE PASSOU — GSD + Ponytail presentes e interoperáveis. Sessão liberada."
  exit 0
else
  echo "GATE FALHOU — instale o que falta (scripts/gsd-install.sh) e rode de novo. Não prossiga sem os dois."
  exit 1
fi
