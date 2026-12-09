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

Phase: 3 of 3 in M2 (End-to-end proof) — PENDING
Plan: ainda não criado/validado para a fase 3
Status: contrato OSS medido e versionado; autenticação, descoberta/criação do
        espaço, `list repository` e ciclo login → status → CRUD → restart têm
        evidência na execução registrada abaixo. A prova final automatizada de
        CRUD + PR sem credenciais Cloud (REQ-206/207) permanece pendente.
Last activity: 2026-12-09 — fase independente 05 concluída: Ponytail upstream como plugin de workspace; gate validado. M2 fase 3 segue pendente e sem decisão de espaço.

Progress: [███████░░░] 67% — duas das três fases do M2 estão concluídas; a fase 3
          exige plano validado e decisão explícita sobre política de espaço OSS.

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

Last session: 2026-12-09
Current branch: `arena/babe8cd9-harness-io-cli` (base `b5f64e4f29c8a359d98a0d7638d3b5b3dc4cd737`)
Stopped at: fase independente 05 (Ponytail upstream plugin) concluída com limite de validação do host; M2 fase 3 continua pendente de decisão explícita sobre política de espaço OSS.
Resume files: `.planning/phases/05-ponytail-plugin/05-01-SUMMARY.md`, `.planning/phases/05-ponytail-plugin/05-01-VERIFICATION.md`; para retomar M2, `.planning/milestones/M2-oss-flavor/ROADMAP.md` e `.planning/phases/04-oss-modules/04-DIVERGENCES.md`

## Entrega (2026-12-08)

- PR #1 (fundação + Milestone 1 + CI): **mergeado** `cedbc42`
- PR #2 (observer): mergeado `4c7c64c`
- PR #3 (observer sem issues): mergeado `0e36635`
- PR #4 (observer summary+artifact): mergeado `cb82abf`
- Observer validado: run success, artifact 90d, alerta = run vermelho
- `main` protegido + issues desabilitadas → observer não usa issue/commit

## Auditoria inicial de continuidade (2026-12-09, antes da fase 05)

- Na auditoria inicial (antes da fase 05), GSD Core `@opengsd/gsd-core@1.24.0` estava instalado e Ponytail 5.3.3 estava copiado como 6 skills em `.claude/skills/`; a migração seguinte substituiu esse arranjo.
- `scripts/gsd-verify.sh`: PASS; GSD Core runtime, Ponytail canônico/ativo e interoperabilidade verificados.
- `scripts/gsd-graph-sync.sh` e `gsd-graph repair`: executados; grafo com 840 nós, 81 triplas, 55 fontes; `stale=false`, `projection_stale=false`. 45 itens de revisão permanecem pendentes (não aceitos automaticamente); grafo é artefato regenerável e gitignored.
- Instalação funcionou em Node 22.22.3 com aviso `EBADENGINE` (Core requer Node ≥24). Go/Docker indisponíveis; nenhuma validação de build ou E2E foi alegada nesta sessão.
- Revisão da continuidade: M1 concluído, M2 fases 1–2 concluídas, M2 fase 3 pendente. Não executar autonomia até decisão de espaço OSS e plano aprovado.

## Execução fase independente 05 — tooling (2026-12-09)

- Fase 05 concluída conforme `.planning/phases/05-ponytail-plugin/05-01-SUMMARY.md` e verificada em `05-01-VERIFICATION.md`.
- Ponytail 5.3.3 agora vem do clone upstream `v5.3.3` em `.claude/plugins/ponytail`, ativado pela configuração de workspace versionada `.claude/settings.json`; a cópia vendorizada `.gsd/skills/` foi removida.
- Instalador idempotente, gate PASS, JSON/shell syntax/diff checks PASS. O host Claude Code não existe no sandbox, então trust/ativação efetiva não foi testado.
- GSD Graph depois da migração: 867 nós, 81 triplas, 52 fontes; `stale=false`, `projection_stale=false`; 46 itens de revisão continuam sem resolução automática.
- M2 fase 3 continua pendente da decisão de política de espaço OSS; esta entrega não a iniciou.
