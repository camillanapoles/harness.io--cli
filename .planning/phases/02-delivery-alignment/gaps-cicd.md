# Gaps — ci/cd/pipeline × fork (Plan 02-01)

**Data:** 2026-12-08 · **Método:** leitura de `ci/cd/pipeline.spec.yaml` + `modules/pipeline/` vs fork `app/pipeline/` + `app/api/controller/{pipeline,execution,trigger,service,template}` (via `gh api`)

## CLI

- **ci** (4 nouns): `annotate`, `error`, `coverage`, `pipeline_artifact` — comandos de step local (lite-engine), sem chamada de API (exceto coverage/artifact)
- **cd** (4 nouns): `service`, `environment`, `infrastructure`, `service_override` — CRUD completo (list/get/create/update/delete + move_config)
- **pipeline** (17 nouns, 56 comandos): `pipeline` (CRUD + execute/execute:dynamic/execute:input_set), `execution` (get/list/abort/retry/inputs/retry_history), `execution_step`, `execution_log`, `trigger` (CRUD + enable/disable), `input_set`, `runtime_input_template`, `template`, `template_version`, `pipeline_v1`, `pipeline:summary`, `approval_instance` (approve/reject), `freeze_window`, `global_freeze`, `execution_result`, `execution_result_dynamic`, `execution_inputs`

## Fork

- `app/pipeline/`: canceler, checks, commit, converter, file, logger, manager, resolver, runner, scheduler, triggerer (engine interno)
- `controller/pipeline`: create, delete, find, update
- `controller/execution`: cancel, create, delete, find, list
- `controller/trigger`: create, delete, find, list, update
- `controller/service`: create, delete, find, list, update (service accounts)
- `controller/template`: create, delete, find, update, validate

## Mapeamento

| Noun do fork | Noun do CLI | Status |
|---|---|---|
| pipeline (CRUD) | `pipeline` (CRUD + execute) | ✅ Coberto (CLI é superconjunto) |
| execution (create/cancel/list/find/delete) | `execution` (get/list/abort/retry/inputs) | ✅ Coberto — `delete` do fork é omissão intencional (executions são registros imutáveis) |
| trigger (CRUD) | `trigger` (CRUD + enable/disable) | ✅ Coberto |
| runner/scheduler | `execute pipeline` | ✅ Coberto (execute = run) |
| checks | `execution_step` | ✅ Coberto |
| canceler/manager/resolver/converter | — | N/A — engine interno, não recurso de API |
| service (service accounts) | `code_principal` / platform | ✅ Coberto em outro módulo |
| template (CRUD/validate) | `template` (CRUD) | ✅ Coberto |
| — (input sets, freeze windows, approvals) | `input_set`, `freeze_window`, `approval_instance`, … | SaaS-only no CLI — sem contraparte no fork (não é gap) |
| — (step local: annotate/coverage) | `ci` (4 nouns) | SaaS lite-engine — sem contraparte no fork (não é gap) |
| — (CD: services/environments) | `cd` (4 nouns) | SaaS Harness CD — sem contraparte no fork (não é gap) |

## Conclusão

**Zero gaps críticos.** O CLI é superconjunto do fork em delivery (SaaS adiciona input sets, freeze, approvals, CD, step local). Nenhuma mudança de spec necessária.
