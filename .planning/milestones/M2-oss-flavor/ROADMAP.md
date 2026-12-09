# Roadmap: Milestone 2 — OSS flavor: o CLI contra o Harness Open Source

## Overview

O CLI hoje é 100% Cloud-first (`/gateway/*`, `/ng/api/*`, `/code/api/v1/*`, `app.harness.io`, `accountIdentifier`). O Milestone 2 o torna utilizável contra o **Harness Open Source** (`harness/harness`, grátis), que serve apenas `/api/v1/*`.

O C2 (`modules/server`) já dá ao CLI a capacidade de subir/inpecionar/derrubar o OSS localmente — provado no CI. O que falta é o **client** saber falar o contrato OSS.

**Princípio (Ponytail):** uma camada nova (adapter), não N specs reescritos. Se o adapter resolver `code` + `user`/`spaces`, o resto herda.

## Phases

**Phase Numbering:**
- Integer phases (1, 2): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

- [x] **Phase 1: OSS client adapter** - `flavor: oss` reescreve path/query/headers no client
- [ ] **Phase 2: OSS-capable modules** - parcial: REQ-204 tem evidência de CRUD, mas REQ-205 (fork/sync) segue **UNPROVEN** contra a imagem release testada; ver `06-01-SUMMARY.md`.
- [x] **Phase 3: End-to-end proof** - critérios REQ-206/207 provados no run `48229273635`; isso não fecha o blocker REQ-205 da Fase 2.

## Phase Details

### Phase 1: OSS client adapter
**Goal**: Com `flavor: oss` no profile, o client reescreve o contrato Cloud para o contrato OSS sem tocar em cada spec.
**Depends on**: Nothing (first phase)
**Requirements**: REQ-201, REQ-202, REQ-203
**Success Criteria** (what must be TRUE):
  1. `pkg/auth` ou `pkg/client` expõe um adapter que, em `flavor: oss`, converte `/code/api/v1/X` → `/api/v1/X` e remove `accountIdentifier`
  2. Paths sem contraparte OSS (`/gateway/*`, `/ng/api/*`, `/pipeline/api/*`, `/ccm/*`, …) falham com mensagem clara: "não suportado no Harness OSS"
  3. Teste unitário cobre os três casos: reescrita, remoção de query, recusa explícita
**Plans**: 1 plan

Plans:
- [x] 01-01: Implementar `pkg/auth/ossadapter.go` + testes

### Phase 2: OSS-capable modules
**Goal**: `code` funciona contra `/api/v1` e recusa com clareza quando não há contraparte.
**Depends on**: Phase 1
**Requirements**: REQ-204, REQ-205
**Success Criteria** (what must be TRUE):
  1. `harness list repository` / `get repository <id>` / `create repository` funcionam contra o OSS
  2. `create repository:fork` e `execute repository:fork_sync` funcionam contra o alvo OSS suportado — **UNPROVEN** pela imagem release no run atual: `/fork` existe no source `main`, mas não na release que fornece `harness/harness:latest`.
  3. Comandos sem contraparte OSS (`ci`, `cd`, `ccm`, `iacm`, `gitops`) dizem isso em uma linha, sem stack trace
**Plans**: 1 plan

### Phase 3: End-to-end proof
**Goal**: CI prova o ciclo completo, sem intervenção humana.
**Depends on**: Phase 2
**Requirements**: REQ-206, REQ-207
**Success Criteria** (what must be TRUE):
  1. `oss-e2e.yml` sobe o OSS via `server:start`, cria token, roda `create repository` + `list repository` + `create pr`
  2. O step de "Cloud path" deixa de ser esperado-falha e passa a esperado-erro-claro (adapter recusando)
  3. Nenhum step depende de credencial Cloud

## Requirement Index

| ID | Requirement | Phase |
|---|---|---|
| REQ-201 | Adapter reescreve `/code/api/v1/*` → `/api/v1/*` em flavor oss | 1 |
| REQ-202 | Adapter remove `accountIdentifier` em flavor oss | 1 |
| REQ-203 | Paths sem contraparte OSS falham com mensagem acionável | 1 |
| REQ-204 | `code` (repo/branch/commit/tag/pr) opera contra OSS | 2 |
| REQ-205 | `repository:fork` e `repository:fork_sync` operam contra OSS | 2 — **UNPROVEN**: artefato `req205-blocked-by-image` no run `48229273635` |
| REQ-206 | CI prova CRUD de repo + PR contra OSS real | 3 — **PASS** no run `48229273635` |
| REQ-207 | Nenhuma etapa do e2e exige conta Cloud | 3 — **PASS** no run `48229273635` |

## REQ-205 — decisão: bloqueado pelo servidor, não pendente no cliente

Medido em 2026-12-09 (run `48229273635`, artifact `req205-blocked-by-image`):

```
main de harness/harness   Post("/fork")      ✔   (introduzido em 43f0026, 2025-09-03)
                          Post("/fork-sync") ✔
v2.28.0 v2.28.2 v2.28.3   nenhuma rota       ✘
v3.0.0  v3.3.0            nenhuma rota       ✘
```

`harness/harness:latest`, que é o que `execute server:start` sobe, sai de uma
release. **Nenhuma imagem publicada pode servir `/fork`**, então REQ-205 é
improvável contra qualquer servidor OSS distribuído — a lacuna é do processo de
release do servidor, não deste cliente.

O que foi feito no cliente, e está provado:

- os dois comandos existiam mas eram **incalculáveis**: `create_strategy:
  set-fields` validava `--set parent_ref` contra campos de exibição do noun
  `fork` (que descrevem a resposta), recusando no cliente antes de qualquer
  requisição. Trocado por `body_fn` + `no_fields: true`, o mesmo padrão de
  `create pr`.
- o e2e distingue `404 page not found` (rota ausente → servidor antigo, sai 0
  com warning) de `404 Not Found` e demais erros (rota presente → defeito do
  cliente, sai 1). A distinção fica registrada em INVARIANTE 6 e no nome do
  artifact.

Reabrir quando existir uma release de `harness/harness` que contenha `43f0026`;
o e2e volta a provar sozinho, sem mudança de código.
