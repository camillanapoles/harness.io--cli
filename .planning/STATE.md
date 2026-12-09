---
gsd_state_version: '1.0'
status: executing
progress:
  total_phases: 3
  completed_phases: 2
  total_plans: 3
  completed_plans: 2
  percent: 67
---

# Project State

## Project Reference

See: `.planning/PROJECT.md` (created 2026-12-08 — **fundação invariante**)

**NUNCA ESQUECER:** este repositório é **client**. O server é `harness/harness`
(Docker), montado com cache salvo. Este repo **não tem** server nativo e nunca
teve. O objetivo é ser *o server do harness/harness + o client* — orquestrar,
montar, cachear e recuperar, não reimplementar.

**Core value:** harness-cli entrega o conhecimento completo do repo como CLI — spec-driven, descoberta antes de construção.
**Current focus:** Milestone 2 — OSS flavor: o CLI contra o Harness Open Source (`harness/harness`)

## Current Position

Phase: 2 of 3 in M2 (OSS-capable modules) — COMPLETE and now proven end to end
Plan: 1 of 1 in current phase
Status: o contrato HTTP do OSS está medido, versionado e verificado em CI; o CLI
        descobre/cria o espaço sozinho; `list repository` tem caminho provado; e o
        ciclo login → auth status → CRUD → restart passou num servidor OSS real
Last activity: 2026-12-08 — `OSS End-to-End` verde (run 48219190057, commit dcb8ddc)

Progress: [███████░░░] 67% — a fase 3 (REQ-206/207) segue pendente. O bloco de
          autenticação OSS está fechado: login, status e identidade provados.

## Performance Metrics

**Velocity:**
- Total plans completed: 4
- Average duration: —

## Decisions Made

- **`auth status` de um perfil OSS verifica só o que o OSS tem.** Account, org e
  project não existem lá; o status os marca `skipped` e retorna antes do código
  Cloud. Antes disso o CLI aprovava o login e reprovava a si mesmo no comando
  seguinte, pedindo `/ng/api/accounts/` a um servidor que só serve `/api/v1`.
  Registrado como INVARIANTE 5 em `.planning/PROJECT.md`, com teste de regressão.

- **Contrato OSS é medido, não inferido** (`pkg/auth/osscontract.json`), e o CI
  falha na divergência (`scripts/verify-oss-contract.py`). Repositório é
  endereçado como `{space}%2F{repo}` — um único segmento percent-encoded.
- **Usuário novo do OSS não pertence a espaço nenhum** (`memberships = []`), então
  o CLI cria o espaço `default` na primeira necessidade (409 = sucesso).
- **HTTP 200 nunca prova nada neste servidor**: a SPA responde 200 HTML a qualquer
  path inexistente. Prontidão = 401/405 em `/api/v1/user`.
- **Um workflow por PR** (`pr.yml`) com jobs condicionais por impacto. Cinco
  workflows idênticos por push era o custo real do CI (ver `.planning/CI-CONTRACT-AUDIT.md`).
- **`concurrency.group` por tipo de trabalho**, não por nome de arquivo: com
  `github.workflow` cada arquivo forma um grupo próprio e nada é cancelado.

- Fundação: GSD Core 1.24.0 + GSD Graph 0.4.0 + Ponytail 5.3.3 (ver `.gsd/`)
- Fork `harness-IaCM-infra-workspace-agentic` é referência de domínios, não dependência de código
- `harness-docs-kb` privado (403) — base temporária: docs do repo + fork público

## Blockers

- `harness-docs-kb` inacessível — revalidar plano quando liberar
- Go indisponível no sandbox — build/teste em CI (`task build`, `task check:specs`)

## Session Continuity

Last session: 2026-12-08
Stopped at: Milestone 1 completo (4 relatórios de gaps + workflow gsd.yml); backlog G1-G9 registrado
Resume file: `.planning/phases/01-infra-alignment/01-CONTEXT.md`

## Entrega (2026-12-08)

- PR #1 (fundação + Milestone 1 + CI): **mergeado** `cedbc42`
- PR #2 (observer): mergeado `4c7c64c`
- PR #3 (observer sem issues): mergeado `0e36635`
- PR #4 (observer summary+artifact): mergeado `cb82abf`
- Observer validado: run success, artifact 90d, alerta = run vermelho
- `main` protegido + issues desabilitadas → observer não usa issue/commit
