# Phase 2: Delivery alignment - Plan

**Status:** Validated (aguardando execução via `gsd-autonomous` ou manual, após Fase 1)
**Gate:** `scripts/gsd-verify.sh` passa + este plano aprovado (Regra 3, `.gsd/GSD.md`)

## Plan 02-01: Auditar ci/cd/pipeline × fork + fechar gaps + PR

**Objetivo:** Mapear ci (4), cd (4) e pipeline (17) nouns contra `app/pipeline` do fork; fechar gaps; abrir PR de módulo.

**Tarefas:**
1. Ler `pkg/spec/ci.spec.yaml`, `cd.spec.yaml`, `pipeline.spec.yaml` + `modules/pipeline/` (execute, execution_log, approvals).
2. Inspecionar fork: `app/pipeline/{runner,scheduler,triggerer,manager}` (via `gh api`).
3. Relatório `.planning/phases/02-delivery-alignment/gaps-cicd.md` (mesmo formato da Fase 1).
4. Fechar GAPs críticos como spec changes (menor diff, Ponytail full).
5. Validar (YAML + graph sync + verify; `task check:specs` em CI) e abrir PR de módulo.

**Critério de pronto:** PR aberto; gaps fechados ou justificados; grafo sincronizado.

## Plan 02-02: Auditar code × fork + fechar gaps + PR

**Objetivo:** Mapear os 30 nouns de `code.spec.yaml` contra `app/services` (branch, merge, codeowners, label, etc.) do fork; fechar gaps; abrir PR de módulo.

**Tarefas:**
1. Ler `pkg/spec/code.spec.yaml` + `modules/code/` (activity, codeowners, comment).
2. Inspecionar fork: `app/services/{branch,merge,codeowners,label,checkreq,automerge}` (via `gh api`).
3. Relatório `.planning/phases/02-delivery-alignment/gaps-code.md`.
4. Fechar GAPs críticos como spec changes (menor diff, Ponytail full).
5. Validar (YAML + graph sync + verify; `task check:specs` em CI) e abrir PR de módulo.

**Critério de pronto:** PR aberto; gaps fechados ou justificados; grafo sincronizado.
