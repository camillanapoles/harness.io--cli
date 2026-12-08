# Gaps — code × fork (Plan 02-02)

**Data:** 2026-12-08 · **Método:** leitura de `code.spec.yaml` (30 nouns, 66 comandos) vs fork `app/api/controller/{repo,pullreq}` + `app/services/` (via `gh api`)

## CLI (30 nouns)

`repository`, `pr`, `branch`, `commit`, `pr_commit`, `tag`, `pr_comment`, `pr_diff`, `commit_check`, `pr_check`, `pr_diff_text`, `pr_check_log`, `pr_insight`, `pr_review_group`, `repo_settings`, `repo_settings_aicr`, `repo_settings_general`, `pr_reviewer`, `pr_codeowner`, `pr_label`, `repo_label`, `code_principal`, `pr_suggested_reviewer`, `pr_suggested_label`, `pr_success_criterion`, `pr_activity`

## Fork (repo + pullreq controllers)

- **repo:** archive, autolink, blame, check, codeowner, commit, content, create_branch, create_commit_tag, create_fork, default_branch, delete_branch, delete_commit_tag, diff, find, fork_sync, get_branch, get_commit, import, label_*, languages, linked_*, list_activities/branches/commits/paths/pipelines/service_accounts, merge_check/commit/queue, move, pipeline_generate, purge, raw, rebase, restore, rule_*, soft_delete, squash, summary, update, update_public_access
- **pullreq:** activity_list, auto_merge, branch_change_target/delete/restore, check_list, codeowner, comment_*, file_view_*, label_*, mentions, merge, merge_queue, pr_branch_candidates, pr_commits, pr_create, pr_diff, pr_find/list/state/update/view, revert, review_submit, reviewer_*, suggestions, usergroup_reviewer, watcher

## Mapeamento (cobertos)

| Fork | CLI | Status |
|---|---|---|
| repo CRUD | `repository` (list/get/create/update/delete/pull/upload) | ✅ |
| branch (list/get/create/delete) | `branch` (list/get/create/delete) | ✅ |
| commit (get/list) | `commit` (list/get) | ✅ |
| tag (list/create/delete) | `tag` (list/create/delete) | ✅ |
| PR (create/list/find/update/merge/close/reopen/draft/ready/review) | `pr` + `execute pr:*` | ✅ |
| comment (create/update/delete/status) | `pr_comment` (list/create/update/status/delete) | ✅ |
| reviewer (list/add/delete/suggest) | `pr_reviewer` + `pr_suggested_reviewer` | ✅ |
| label (list/assign/unassign/suggest) | `pr_label`/`repo_label` + `execute pr:label/unlabel` + `pr_suggested_label` | ✅ |
| codeowner | `pr_codeowner` | ✅ |
| check (list) | `pr_check`/`commit_check` | ✅ |
| activity | `pr_activity` | ✅ |
| diff | `pr_diff` | ✅ |
| pr_commits | `pr_commit` | ✅ |
| repo rules/settings | `repo_settings:aicr/general` | ✅ (parcial — ver backlog) |

## Gaps (fork tem, CLI não tem)

| # | Gap | Prioridade | Ação |
|---|---|---|---|
| G1 | **fork** (`create_fork`, `fork_sync`) — CLI tem `pull` (clone) mas não `fork` | **Alta** — operação SCM fundamental | Backlog: novo noun `repository:fork` ou `fork` (verificar endpoint SaaS antes de specar) |
| G2 | **merge_queue** (`enable/get/prioritize/remove/clear/list`) — CLI tem `pr_success_criterion` mas não operações de fila | Média — workflow novo do fork | Backlog: noun `merge_queue` (verificar endpoint SaaS) |
| G3 | **rebase/squash/revert** — CLI `pr` tem merge/close mas não essas operações | Média | Backlog: variants `execute pr:rebase/squash/revert` (verificar endpoint SaaS) |
| G4 | **auto_merge** (`enable/disable/get`) — CLI `execute pr:merge` é manual | Baixa | Backlog: flag ou variant (verificar endpoint SaaS) |
| G5 | **autolink** (CRUD) — OSS-specific | Baixa — intencional | Documentado, sem ação (SaaS pode não expor) |
| G6 | **blame/languages/content/list_paths/raw** — CLI foca em PR workflow, não conteúdo de arquivo | Baixa — intencional | Documentado, sem ação (usar git) |
| G7 | **linked** (linked repos) — OSS-specific | Baixa — intencional | Documentado, sem ação |
| G8 | **watcher/mentions/file_view** — operações menores de PR | Baixa | Documentado, sem ação |
| G9 | **archive/purge/move/restore/soft_delete** — CLI `delete` cobre remoção | Baixa — intencional | Documentado, sem ação |

## Conclusão

**Nenhum gap crítico fechado nesta fase.** G1 (fork) é o único gap de alta prioridade, mas exige verificar o endpoint SaaS antes de specar (golden rule: discover before construct — sem adivinhar path). Nenhuma mudança de spec às cegas. Backlog G1–G9 registrado para fase futura com acesso à referência de API SaaS.

**Por que não specar G1 agora:** o CLI targeta endpoints SaaS (`/gateway/...`, `/code/api/v1/...`), não a API do fork. Sem a referência do endpoint SaaS para fork, escrever o spec seria adivinhar — viola a regra de descoberta do `AGENTS.md`. O próximo passo é obter a referência (docs SaaS ou `harness get noun` em ambiente autenticado) e então specar.

---

## G1 FECHADO (2026-12-08) — fork especado

**Descoberta antes de construir** (golden rule respeitada):
1. Fork OSS: `POST /api/v1/repos/{repo_ref}/fork` e `/fork-sync` em `app/router/api.go:416-417`; corpo em `app/api/controller/repo/create_fork.go` → `{parent_ref, identifier, fork_branch}`.
2. SaaS: confirmado na API reference — `POST /code/api/v1/repos/{repo_identifier}/fork` (mesmo corpo) e `POST .../fork-sync` (`{branch, branch_commit_sha, branch_upstream}`). Flag `CODE_FORK_ENABLED`.

**Gramática** (per `docs/verb-variants.md`: estado = `create`, ação = `execute`; variant < noun):
- `harness create repository:fork <repo_id> --set identifier=<fork_id> parent_ref=<space_ref> [fork_branch=<branch>]`
- `harness execute repository:fork_sync <fork_id> --set branch=<b> branch_commit_sha=<sha> [branch_upstream=<b>]`

**Implementação:**
- `pkg/spec/code.spec.yaml`: 2 comandos + nouns `fork`/`fork_sync` (fields_noun) + `default_branch`/`is_public` com `mutable_on: create` + seção no `help_text`.
- Sem Go novo — 100% spec (set-fields usa `MutableFieldsFor(noun, create)`).
- Validação estrutural local OK (68 comandos, sem duplicata); `task check:specs` roda no CI (Go indisponível no sandbox).

**Backlog restante:** G2 merge_queue, G3 rebase/squash/revert, G4 auto_merge — mesmo padrão de descoberta (OSS router + API reference) antes de specar.
