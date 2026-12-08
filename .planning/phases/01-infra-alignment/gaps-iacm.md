# Gaps — iacm × fork (Plan 01-01)

**Data:** 2026-12-08 · **Método:** leitura de `pkg/spec/iacm.spec.yaml` + `modules/iacm/` vs fork `camillanapoles/harness-IaCM-infra-workspace-agentic` (via `gh api`)

## CLI (6 nouns, 15 comandos)

| Noun | Comandos |
|---|---|
| `workspace` | list, get, execute, execute:synth, execute:diff |
| `host` | list, get |
| `inventory` | list, get |
| `playbook` | list, get |
| `registry_module` | list, get |
| `provider` | list, get |

## Fork (domínios de infra)

- `infraprovider/` (Docker infra para Gitspaces) + `app/services/infraprovider/` (create/list/update/delete config, resource, template, gateway)
- `app/api/controller/infraprovider/`
- Busca por `terraform` e `ansible` no fork: **0 hits**

## Mapeamento

| Noun do fork | Noun do CLI | Status |
|---|---|---|
| infraprovider (Docker, Gitspaces) | — | **N/A** — conceito diferente (dev environments, não Terraform state) |
| (Terraform/OpenTofu workspaces) | `workspace` | **SaaS-only** — sem contraparte no fork |
| (Ansible hosts/inventories/playbooks) | `host`, `inventory`, `playbook` | **SaaS-only** — sem contraparte no fork |
| (Module registry) | `registry_module` | **SaaS-only** — sem contraparte no fork |
| (Cloud providers) | `provider` | **SaaS-only** — sem contraparte no fork |

## Conclusão

**Zero gaps a fechar.** IACM (Terraform/OpenTofu + Ansible) é módulo SaaS do Harness, ausente no fork open-source. A cobertura do CLI já está completa para o que o fork oferece (nada). Nenhuma mudança de spec necessária (Ponytail: menor mudança completa = nenhuma).

**Backlog futuro (fora desta fase):** o fork tem `infraprovider` + `gitspace` (dev environments) sem noun correspondente no CLI. Adicionar seria um **novo módulo** (mudança de core) — registrar como fase futura, não como gap desta auditoria.
