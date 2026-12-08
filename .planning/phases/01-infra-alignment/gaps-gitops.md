# Gaps — gitops × fork (Plan 01-02)

**Data:** 2026-12-08 · **Método:** leitura de `pkg/spec/gitops.spec.yaml` + `modules/gitops/` vs fork `camillanapoles/harness-IaCM-infra-workspace-agentic` (via `gh api`)

## CLI (18 nouns, 51 comandos)

`gitops_agent`, `gitops_application`, `gitops_cluster`, `gitops_repository`, `gitops_application_set`, `gitops_argo_project`, `gitops_app_project_mapping`, `gitops_autocreate_log`, `gitops_tree`, `gitops_event`, `gitops_log`, `gitops_resource`, `gitops_action`, `gitops_metrics`, `gitops_dashboard`, `gitops_repocred`, `gitops_clusterlink`

## Fork (controllers em `app/api/controller/`)

`check`, `connector`, `execution`, `githook`, `gitspace`, `infraprovider`, `keywordsearch`, `lfs`, `logs`, `migrate`, `pipeline`, `plugin`, `principal`, `pullreq`, `repo`, `reposettings`, `secret`, `service`, `serviceaccount`, `space`, `system`, `template`, `trigger`, `upload`, `user`, `usergroup`, `webhook`

**Sem controller `gitops` ou `argo`.** GitOps (ArgoCD) é módulo SaaS do Harness, ausente no fork open-source.

## Mapeamento

| Noun do fork | Noun do CLI | Status |
|---|---|---|
| (ArgoCD agents/apps/clusters) | `gitops_agent`, `gitops_application`, `gitops_cluster`, … (18 nouns) | **SaaS-only** — sem contraparte no fork |

## Conclusão

**Zero gaps a fechar.** GitOps (ArgoCD) é módulo SaaS, ausente no fork. A cobertura do CLI já está completa para o que o fork oferece (nada). Nenhuma mudança de spec necessária (Ponytail: menor mudança completa = nenhuma).

**Nota:** os domínios que o fork **tem** (SCM/code, pipeline/CI, gitspace) são auditados na Fase 2 (`02-delivery-alignment`), não aqui.
