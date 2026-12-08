# Phase 1: Infra alignment - Context

**Gathered:** 2026-12-08
**Status:** Ready for planning

## Phase Boundary

Auditar os specs `iacm` (6 nouns: workspace, host, inventory, playbook, registry_module, provider) e `gitops` (18 nouns: agent, application, cluster, repository, application_set, argo_project, app_project_mapping, autocreate_log, tree, event, log, resource, action, metrics, dashboard, repocred, clusterlink) contra os domínios de infra do fork `harness-IaCM-infra-workspace-agentic` (infraprovider, ArgoCD). Fechar gaps críticos como spec changes. Entrega: 1 PR de módulo.

## Implementation Decisions

### Referência vs dependência
- **D-01:** O fork é **referência de domínios**, não dependência de código. O CLI é cliente de API (spec-driven); o fork é o servidor. Alinhamento = auditoria de cobertura noun/verb, nunca import de código do fork.
- **D-02:** `harness-docs-kb` está bloqueado (403). Base = docs deste repo + fork público. Quando o KB liberar, revalidar este plano (sync + revisão).

### Escopo e PR
- **D-03:** PR de **módulo** (iacm + gitops). Sem tocar core (`harnessapp.go`, `pkg/spec/spec.go`). Se um gap exigir core, abrir PR de core primeiro (Regra 5, `.gsd/GSD.md`).
- **D-04:** Ordem: auditar primeiro (01-01), fechar gaps depois (01-02). Sem spec novo sem gap documentado.

### Execução
- **D-05:** Ponytail **full** ativo no execute: menor diff completo, stdlib antes de dependência, sem abstração não pedida.
- **D-06:** Go indisponível no sandbox — `task build` / `task check:specs` / `go test` rodam em CI. Localmente: validar YAML (parse) + `gsd-graph sync` + `scripts/gsd-verify.sh`.

### Claude's Discretion
- Formato do relatório de gaps (tabela no PR vs arquivo em `.planning/`): planner decide, preferindo arquivo em `.planning/` para continuidade.

## Specific Ideas

- Mapear cada noun do fork para noun do CLI; gap = noun sem correspondente OU verbo faltando para operação óbvia (ex.: `execute workspace` plan/apply).
- Reaproveitar `harness get module <m>` / `harness get noun <n>` como fonte de verdade do CLI (nunca hardcodar catálogo).
