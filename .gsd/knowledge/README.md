# Knowledge — doc completa do repo convertida em conhecimento

> Índice humano do conhecimento deste repositório. Complementa o grafo `.gsd-graph/graph.v1.json` (505 nós, 80 triplas, offline).
> Pergunte pelo grafo primeiro: `gsd-graph ask "<pergunta>"` · `gsd-graph why <a> <b>` · `gsd-graph query <termo>`.
> Regenerar grafo: `scripts/gsd-graph-sync.sh`.

## 1. O que é o harness-cli

CLI unificada, spec-driven, em Go, para toda a plataforma Harness. Gramática única: **`harness <verb> <noun> [id] [flags]`** — verbo sempre primeiro. Comandos declarados em YAML (`pkg/spec/*.spec.yaml`), wiring em Cobra no startup. Agentes raramente tocam Go — o trabalho é spec.

- **20 specs, 725 comandos**, 13 módulos (`modules/`), ~25k palavras de doc.
- Self-describing: `harness get module <m>` (modelo de domínio), `harness get noun <n>` (campos + verbos), `harness list noun --matrix`, `harness <verb> <noun> --help`.
- Saída humana (tabela) ou máquina (`json`/`jsonl`/`yaml`/`csv`/`tsv`/`markdown`).

## 2. Verbos (significado fechado por padrão)

| Verbo | Significado | Segurança |
|---|---|---|
| `list` | Zero ou mais recursos, paginado | Leitura — livre |
| `get` | Um recurso por id | Leitura — livre |
| `create` | Novo recurso (`-f file.yaml` ou `--set`) | Escrita — confirmar |
| `update` | Modifica por id (`--set`/`--del` ou `-f`) | Escrita — confirmar |
| `delete` | Remove irreversível | Escrita — confirmar |
| `execute` | Inicia trabalho (run, merge, approval) | Escrita — confirmar |

Regras de classificação: `docs/verbs.md` (3 testes: efeito no Harness? id identifica o noun? shape conta a verdade antes do dispatch?). Decisão verbo/noun/variant/field: `docs/verb-variants.md`. Arquitetura/registry/dispatch: `docs/verb-arch.md`.

## 3. Módulos e specs

| Módulo | Spec | Comandos | Domínio |
|---|---|---|---|
| `pipeline` | `pipeline.spec.yaml` | 56 | Execução, logs SSE, steps, approvals, input_sets, templates |
| `platform` | `platform.spec.yaml` | 68 | Orgs, projects, users, connectors, secrets, principals |
| `code` | `code.spec.yaml` | 66 | Repos, PRs, branches, commits, tags, AI review |
| `gitops` | `gitops.spec.yaml` | 51 | Argo CD agents, apps, clusters, ApplicationSets |
| `har` (plugin) | `har.spec.yaml` | 53 | Artifact Registry (push/pull) — binário separado |
| `fme` | `fme.spec.yaml` | 56 | Feature flags, targeting, flagsets |
| `rt` | `rt.spec.yaml` | 41 | Runtime / composite |
| `ccm` | `ccm.spec.yaml` | 33 | Cloud Cost Management (budgets, anomalies) |
| `scs` | `scs.spec.yaml` | 27 | Source Control / SCM |
| `core` | `core.spec.yaml` | 22 | auth, install, version |
| `cd` | `cd.spec.yaml` | 22 | Services, environments, infra, overrides |
| `vibeapps` | `vibeapps.spec.yaml` | 19 | Vibe apps (deploy, logs, push/pull) |
| `iacm` | `iacm.spec.yaml` | 15 | Terraform/OpenTofu workspaces, plan/apply, drift |
| `sto` | `sto.spec.yaml` | 12 | Security Testing Orchestration |
| `governance` | `governance.spec.yaml` | 11 | OPA policies, policy sets |
| `kg` | `kg.spec.yaml` | 9 | Knowledge Graph (tipos, HQL) |
| `ci` | `ci.spec.yaml` | 8 | Annotations, coverage, pipeline artifacts (step local) |
| `audit` | `audit.spec.yaml` | 2 | Audit trail |
| `aievals` (hidden) | `aievals.spec.yaml` | 97 | AI Evals (datasets, runs, suites) |
| `autonomous_work` (hidden) | `autonomous_work.spec.yaml` | 57 | ADLC — work items, budgets, teams, agent dispatch |

## 4. Docs (o que cada uma ensina)

| Doc | Ensina |
|---|---|
| `README.md` (918 linhas) | Visão geral, install, quickstart, gramática, auth, discovery, módulos, formatos, profiles, exit codes, build |
| `AGENTS.md` (300 linhas) | Guia do agente: gramática, discovery, specs, path templating, `id_parts` vs `requires_parentid`, expr-lang, paging, gRPC-gateway, como adicionar spec |
| `docs/verbs.md` (418) | Classificação de operação por verbo (fronteiras) |
| `docs/verb-variants.md` (258) | Quando criar verbo, noun, `noun:variant` ou field |
| `docs/verb-arch.md` (99) | Gramática verb-first, registry, dispatch |
| `docs/auth.md` (302) | 4 modos (profile, env var, SSO, pipeline), ordem de resolução, perfis |
| `docs/format.md` (263) | Formatos, `--columns`/`--fields`, paging, stdout limpo |
| `docs/ci.md` (265) | Comandos de step (annotations, coverage, artifacts) |
| `docs/mutation.md` (93) | `mutable_path`, `update_body_pick`, get-then-put/patch, coleções |
| `docs/plugins.md` (139) | Builtin vs plugin module, quando usar cada |
| `docs/paging.md` (27) | `--offset`/`--limit`/`--all`/`--count`, heurística para agentes |
| `docs/manual-install.md` (131) | Install manual (air-gapped, mirror, Docker) |
| `docs/contributing.md` (31) | PR scope core vs module, CODEOWNERS |
| `docs/claude-skill.md` (144) | Skill do agente: golden rule (discover before construct), paginação default 20, segurança read vs mutate |

## 5. Conceitos-chave (para o grafo e para fases)

- **Spec-driven:** `nouns` (fields: id, expr, label, field_type, mutable_path) + `commands` (`verb noun[:variant]` → `handler_type: endpoint`). `//go:embed *.spec.yaml` em `spec.go`.
- **Path templating:** `{{ctx.parentId}}`, `{{ctx.idParts[N]}}`, `auth.account/org/project`, `flags.*`. `id_parts` vs `requires_parentid` vs `id_formats`.
- **expr-lang:** `nil` pula a chave, `??` null-coalescing, `concat`, `epochMs`, `multiparam`. Testar isolado: `task testexpr -- '<expr>' '<envJSON>'`.
- **Paging:** `page_header` (v1 REST), `flat_list` (gRPC-gateway), `page_index` (legado). gRPC-gateway: POST + `x-tenant-id: auth.account`, body `{}` mesmo vazio.
- **PR scope:** módulo ou core, nunca os dois. Novo módulo = core (wiring em `harnessapp.go`).
- **Build:** `task build` (core + har), `task build:main` (só core), `task check:specs`, `go test ./...`. Binário ativo: `~/.local/bin/harness`.

## 6. Alinhamento Harness OSS

- Fork público `camillanapoles/harness-IaCM-infra-workspace-agentic` (fork de `harness/harness`, `cnmfs/main`): referência open-source de SCM, CI/CD, Gitspaces, registries, IaCM. Specs deste CLI (`iacm`, `gitops`, `ci`, `cd`, `pipeline`, `code`) espelham esses domínios.
- `harness-docs-kb`: privado (403) — pendente. Quando liberar, sincronizar aqui + grafo (`gsd-graph sync --corpus <kb>`).
