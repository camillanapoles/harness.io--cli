# Roadmap: Milestone 1 — Alinhamento com o fork Harness OSS

## Overview

Auditar os specs do harness-cli contra os domínios do fork público `camillanapoles/harness-IaCM-infra-workspace-agentic` (fork de `harness/harness`), fechar gaps de nouns/verbs por domínio e sincronizar o grafo de conhecimento. Produção incremental: uma fase = um incremento verificável.

## Phases

**Phase Numbering:**
- Integer phases (1, 2): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

- [x] **Phase 1: Infra alignment** - IaCM + GitOps: auditar e fechar gaps
- [x] **Phase 2: Delivery alignment** - CI/CD/Pipeline + Code: auditar e fechar gaps

## Phase Details

### Phase 1: Infra alignment
**Goal**: Specs `iacm` e `gitops` cobrem os domínios de infra do fork sem gaps críticos
**Depends on**: Nothing (first phase)
**Requirements**: REQ-01, REQ-02
**Success Criteria** (what must be TRUE):
  1. Cada noun do fork (workspaces, providers, agents, apps, clusters) tem noun correspondente no CLI ou gap documentado
  2. `task check:specs` passa e `gsd-graph sync` reflete as mudanças
  3. PR de módulo (iacm + gitops) aberto com diff mínimo (Ponytail full)
**Plans**: 2 plans

Plans:
- [x] 01-01: Auditar iacm (6 nouns) × fork infraprovider/IACM — listar gaps
- [x] 01-02: Auditar gitops (18 nouns) × fork ArgoCD — fechar gaps + PR

### Phase 2: Delivery alignment
**Goal**: Specs `ci`, `cd`, `pipeline` e `code` cobrem os domínios de delivery do fork sem gaps críticos
**Depends on**: Phase 1
**Requirements**: REQ-03, REQ-04
**Success Criteria** (what must be TRUE):
  1. Cada noun do fork (pipelines, executions, repos, PRs) tem noun correspondente no CLI ou gap documentado
  2. `task check:specs` passa e `gsd-graph sync` reflete as mudanças
  3. PRs de módulo (ci/cd/pipeline, code) abertos com diff mínimo
**Plans**: 2 plans

Plans:
- [x] 02-01: Auditar ci/cd/pipeline (4+4+17 nouns) × fork pipeline/runner — fechar gaps + PR
- [x] 02-02: Auditar code (30 nouns) × fork code services — fechar gaps + PR
