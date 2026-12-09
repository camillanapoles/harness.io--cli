---
gsd_state_version: '1.0'
status: executing
progress:
  total_phases: 3
  completed_phases: 3
  total_plans: 3
  completed_plans: 3
  percent: 100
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

Phase: 3 of 3 in M2 (CI proves the OSS contract) — CLOSED
Plan: 1 of 1 in current phase
Status: REQ-206 e REQ-207 provados no e2e; REQ-205 **bloqueado pelo servidor**,
        não pendente no cliente (ver ROADMAP M2).
Last activity: 2026-12-09 — `OSS End-to-End` verde (run 48229273635, commit 4943eed)
        e `PR` verde (run 48229281473). Artifacts do e2e:
        `build-ok`, `server-docker_harness_harness_latest`,
        `req205-blocked-by-image`.

Progress: [██████████] 100% — o M2 está completo em tudo o que este repositório
          controla. REQ-205 fica aberto por dependência externa medida, com
          condição de reabertura escrita: a primeira release de `harness/harness`
          que contenha `43f0026`.

### REQ-205 — por que não conta como pendência

`POST /repos/{ref}/fork` existe no `main` de `harness/harness` (43f0026,
2025-09-03) e em **nenhuma** tag de release (v2.28.0, v2.28.2, v2.28.3, v3.0.0,
v3.3.0). `harness/harness:latest` sai de release, então nenhuma imagem publicada
pode servir o endpoint. O bloqueio é do release do servidor.

O que dependia deste repositório foi corrigido e está provado nos dois runs
verdes: os dois comandos eram *incalculáveis* (validação de `--set` contra campos
de resposta) e agora usam `body_fn` + `no_fields`; e o e2e distingue rota ausente
de recurso ausente em vez de acusar o cliente (INVARIANTE 6).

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
