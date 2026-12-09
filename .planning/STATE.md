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

Fase 1 concluída. Fase 2 parcial: REQ-204 tem evidência de CRUD; REQ-205 (fork/sync) permanece **UNPROVEN** contra a imagem release no run `48229273635` (artefato `req205-blocked-by-image`).
Fase 3 (prova E2E dos critérios REQ-206/207) passou no mesmo run: CRUD + PR, recusa Cloud-only sem credencial Cloud e persistência após restart.
M2 ainda não está completo por causa de REQ-205. Próxima ação é GSD discuss/plan para definir uma prova compatível com a versão do servidor que o CLI realmente distribui; sem construir/implementar antes de plano validado.
Política de espaço OSS: **decidida** em `.planning/PROJECT.md` INVARIANTE 2b; não reabrir.
Last activity: 2026-12-09 — auditoria retrospectiva da execução E2E e reconciliação GSD em `.planning/phases/06-m2-e2e-verification/`.

Progress: 67% por fases: Fase 1 e critérios da Fase 3 verificados; Fase 2 segue aberta até resolver a evidência de REQ-205. Não interpretar o percentual como M2 concluído.

### O que esta branch apurou sobre REQ-205 (medido, não inferido)

O blocker não é a ausência de teste: os dois comandos eram **incalculáveis**.
`create_strategy: set-fields` validava `--set parent_ref` contra os campos do
noun `fork`, que descrevem a **resposta** — a chamada morria no cliente, sem
requisição. Corrigido para `body_fn` + `no_fields: true` (o padrão de
`create pr`), com `createForkBodyFn` / `forkSyncBodyFn` registrados em
`modules/code/code.go`.

Levantamento das tags, por `api.github.com` (o clone local é raso e não serve
como cronologia):

```
main de harness/harness   Post("/fork")      ✔   (43f0026, "create fork API", 2025-09-03)
                          Post("/fork-sync") ✔
v2.28.0 v2.28.2 v2.28.3   nenhuma rota       ✘
v3.0.0  v3.3.0            nenhuma rota       ✘
```

`harness/harness:latest` sai de release, então **nenhuma imagem publicada pode
servir `/fork`** — é por isso que a prova é impossível hoje, e não por falta de
teste. O e2e passa a distinguir `404 page not found` (rota ausente → warning,
sai 0) de `404 Not Found` (rota presente → defeito do cliente, sai 1), e publica
o estado em `req205-blocked-by-image` e a identidade do servidor em
`server-docker_harness_harness_latest`. Registrado como INVARIANTE 6.

Reabrir quando houver release contendo `43f0026`; o e2e volta a provar sozinho,
sem mudança de código.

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

- **REQ-205 não provado:** o run E2E testou a imagem release `harness/harness:latest`, sem a rota `/fork` que existe no source `main`; artefato `req205-blocked-by-image`. Definir plano para validar a superfície realmente distribuída, sem mascarar diferença source/release.
- `harness-docs-kb` inacessível — revalidar plano quando liberar.
- Go indisponível no sandbox — build/teste em CI (`task build`, `task check:specs`).

## Session Continuity

Last session: 2026-12-09
Current branch: `arena/babe8cd9-harness-io-cli` (base `b5f64e4f29c8a359d98a0d7638d3b5b3dc4cd737`)
Stopped at: Fase 3 do M2 tem prova REQ-206/207; M2 aguarda resolução planejada de REQ-205 (fork/sync não provado pela imagem release).
Resume files: `.planning/phases/06-m2-e2e-verification/06-01-SUMMARY.md`, `.planning/phases/06-m2-e2e-verification/06-01-VERIFICATION.md`, `.planning/milestones/M2-oss-flavor/ROADMAP.md` e `.planning/phases/04-oss-modules/04-DIVERGENCES.md`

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
- Snapshot histórico antes da decisão de espaço e do run E2E final: M2 fase 3 pendente. Status supersedido pela auditoria GSD de 2026-12-09 em `.planning/phases/06-m2-e2e-verification/`; o blocker atual é REQ-205, não a seleção do espaço.

## Execução fase independente 05 — tooling (2026-12-09)

- Fase 05 concluída conforme `.planning/phases/05-ponytail-plugin/05-01-SUMMARY.md` e verificada em `05-01-VERIFICATION.md`.
- Ponytail 5.3.3 agora vem do clone upstream `v5.3.3` em `.claude/plugins/ponytail`, ativado pela configuração de workspace versionada `.claude/settings.json`; a cópia vendorizada `.gsd/skills/` foi removida.
- Instalador idempotente, gate PASS, JSON/shell syntax/diff checks PASS. O host Claude Code não existe no sandbox, então trust/ativação efetiva não foi testado.
- GSD Graph depois da migração: 867 nós, 81 triplas, 52 fontes; `stale=false`, `projection_stale=false`; 46 itens de revisão continuam sem resolução automática.
- Status desta entrega Ponytail foi supersedido pela auditoria posterior: fase 3 passou para REQ-206/207; M2 segue aberto apenas pelo REQ-205 não provado contra a imagem release.
