---
phase: 5
plan: 01
completed: 2026-12-09
status: completed-with-host-validation-limit
---

# Summary 05-01 — Ponytail plugin upstream no workspace

## Entregue

- `scripts/gsd-install.sh` instala GSD Core/Graph como antes, clona o repositório upstream `DietrichGebert/ponytail` na tag `v5.3.3` e valida versão, manifests e skills.
- `.claude/settings.json` registra marketplace local no clone e habilita `ponytail@ponytail`; `.gitignore` mantém o runtime ignorado, mas versiona essa configuração de projeto.
- Cópias legadas em `.claude/skills/` foram removidas somente após comparação byte a byte com as skills upstream. As skills vendorizadas em `.gsd/skills/` foram removidas do source of truth.
- `scripts/gsd-verify.sh`, `.gsd/GSD.md`, `.gsd/ORCHESTRATION.md`, `AGENTS.md` e `.gsd/STATE.md` agora descrevem o plugin de workspace e o gate atualizado.
- Criados contexto/plano/verificação desta fase independente de tooling; GSD Core continua sendo o framework de trabalho.

## Limites observados

- `claude` CLI não está instalado neste sandbox. Clone, manifests e configuração do projeto foram verificados, mas a ativação pelo host e o prompt de trust/aprovação de hooks só podem ser confirmados ao abrir o workspace no Claude Code.
- O plugin upstream declara ledger local ligado por padrão (`~/.config/ponytail/band/`); webhook opcional permanece vazio. A nota foi registrada em `.gsd/GSD.md`.
- Não altera o bloqueio de produto do Milestone 2 fase 3 (decisão de espaço OSS ainda pendente).
