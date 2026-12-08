# Phase 2: Delivery alignment - Context

**Gathered:** 2026-12-08
**Status:** Ready for planning (após Fase 1)

## Phase Boundary

Auditar os specs `ci` (4 nouns), `cd` (4 nouns), `pipeline` (17 nouns) e `code` (30 nouns) contra os domínios de delivery do fork (`app/pipeline` runner/scheduler/triggerer, `app/services` code: branch, merge, codeowners, label). Fechar gaps críticos. Entrega: 2 PRs de módulo.

## Implementation Decisions

### Referência vs dependência
- **D-01:** Mesmo princípio da Fase 1: fork é referência de domínios, não dependência. Auditoria de cobertura noun/verb.
- **D-02:** Depende da Fase 1 (infra primeiro: sem infra, delivery não tem onde rodar).

### Escopo e PR
- **D-03:** 2 PRs de módulo: (ci/cd/pipeline) e (code). Sem core.
- **D-04:** Reaproveitar o formato de relatório de gaps da Fase 1 (`.planning/phases/01-infra-alignment/gaps-*.md`).

### Execução
- **D-05:** Ponytail **full** no execute. Go em CI.
- **D-06:** `pipeline` tem 17 nouns (maior superfície) — auditar `execution`, `execution_log`, `execution_step`, `approval_instance` primeiro (maior tráfego).

### Claude's Discretion
- Se `code` tiver gaps grandes (30 nouns), dividir 02-02 em dois planos na hora do plan detalhado.
