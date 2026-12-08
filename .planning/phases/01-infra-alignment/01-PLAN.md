# Phase 1: Infra alignment - Plan

**Status:** Validated (aguardando execução via `gsd-autonomous` ou manual)
**Gate:** `scripts/gsd-verify.sh` passa + este plano aprovado (Regra 3, `.gsd/GSD.md`)

## Plan 01-01: Auditar iacm × fork

**Objetivo:** Mapear os 6 nouns de `iacm.spec.yaml` contra os domínios de infra do fork e listar gaps.

**Tarefas:**
1. Ler `pkg/spec/iacm.spec.yaml` (nouns + commands) e `modules/iacm/iacm.go` (help/domain model).
2. Inspecionar fork: `app/services/infraprovider`, `infraprovider/`, docs de IACM no fork (via `gh api`).
3. Produzir tabela: noun do fork → noun do CLI (ou GAP) + verbo faltando (se houver).
4. Salvar relatório em `.planning/phases/01-infra-alignment/gaps-iacm.md`.

**Critério de pronto:** Relatório existe com cada noun do fork mapeado; zero nouns sem classificação.

**Ponytail:** Somente leitura + 1 arquivo de relatório. Sem código.

## Plan 01-02: Auditar gitops × fork + fechar gaps + PR

**Objetivo:** Mapear os 18 nouns de `gitops.spec.yaml` contra o ArgoCD do fork, fechar gaps críticos e abrir PR de módulo.

**Tarefas:**
1. Ler `pkg/spec/gitops.spec.yaml` e `modules/gitops/gitops.go`.
2. Inspecionar fork: ArgoCD agents/apps/clusters/ApplicationSets (via `gh api`).
3. Produzir relatório `.planning/phases/01-infra-alignment/gaps-gitops.md` (mesmo formato do 01-01).
4. Para cada GAP crítico: adicionar noun/verbo em `gitops.spec.yaml` (ou `iacm.spec.yaml` se for IaCM) seguindo `AGENTS.md` § How specs work. Atualizar `modules/<m>/<m>.help.txt` se existir.
5. Validar: parse YAML dos specs alterados + `scripts/gsd-graph-sync.sh` + `scripts/gsd-verify.sh`. (`task check:specs` em CI.)
6. Abrir PR de módulo (iacm + gitops) com relatório de gaps no corpo.

**Critério de pronto:** PR aberto; cada GAP crítico virou spec change ou justificativa documentada; grafo sincronizado.

**Ponytail:** Menor diff que fecha os gaps. Sem core. Sem abstração nova.
