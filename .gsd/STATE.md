# STATE — memória do workspace (atualizar a cada sessão)

Última atualização: 2026-12-08 · Branch: `arena/4187d4d0-harness-io-cli` (base `562b6e9`)

## Fundação (concluído)

- [x] GSD Core 1.24.0 instalado localmente (`--local --claude --profile=core`) — verificado em sandbox
- [x] GSD Graph 0.4.0 sincronizado — 553 nós, 80 triplas, 33 fontes (`AGENTS.md`, `README.md`, `docs/`)
- [x] Ponytail 5.3.3 vendored como softskill (`.gsd/skills/ponytail*`, 6 skills, MIT)
- [x] Regras + continuidade criadas (`.gsd/GSD.md`), roadmap (`.gsd/ROADMAP.md`), orquestração (`.gsd/ORCHESTRATION.md`)
- [x] Gate de verificação criado (`scripts/gsd-verify.sh`) — GSD + Ponytail, exit 1 se faltar
- [x] Conhecimento convertido (`.gsd/knowledge/README.md` + `.gsd-graph/graph.v1.json`)

## Em andamento

- [ ] Milestone 1 (GSD): alinhar specs IaCM/GitOps/CI/CD deste CLI com o fork `harness-IaCM-infra-workspace-agentic` — aguardando `gsd-plan-phase` (discuss → plan → execute → verify → ship)

## Bloqueios

- **harness-docs-kb é privado (HTTP 403).** Não foi possível ler a metodologia-base nem sincronizar. Workaround ativo: docs deste repo + fork IaCM público + roadmap OpenGSD. Ação: liberar acesso ao repo (ou espelhar conteúdo) e então rodar `gsd-graph sync --corpus <kb>` + atualizar `.gsd/knowledge/`.

## Próximos passos (ordem)

1. `scripts/gsd-verify.sh` (gate) → `gsd-discuss-phase` do Milestone 1
2. `gsd-plan-phase` → validar plano → `gsd-autonomous` (Regra 3)
3. Por fase: spec → build (`task build`) → `task check:specs` → `gsd-graph sync` → atualizar este arquivo
4. Quando harness-docs-kb liberar: sincronizar KB → grafo → revalidar plano

## Ambiente

- Node v22.22.3 (GSD Core pede ≥24 — funciona, com aviso; GSD Graph pede ≥22 — ok)
- Go **não** disponível no sandbox — build/teste do CLI deve rodar em CI ou máquina local (`task build`, `task check:specs`, `go test ./...`)
- `.gsd-graph/` é gitignored (regenerável). `.claude/` é gitignored (runtime local).

## Planejamento Milestone 1 (2026-12-08)

- [x] Discuss Fase 1 (`.planning/phases/01-infra-alignment/01-CONTEXT.md`) — 6 decisões
- [x] Plan Fase 1 (`.planning/phases/01-infra-alignment/01-PLAN.md`) — 2 planos validados
- [x] Discuss + Plan Fase 2 (`.planning/phases/02-delivery-alignment/`) — 2 planos validados
- [x] Roadmap do milestone (`.planning/ROADMAP.md`) + estado (`.planning/STATE.md`)
- [ ] Execute: `gsd-autonomous` (gate: plano validado ✓ + verify ✓) ou manual por plano

## Execução Fase 1 (2026-12-08, gsd-autonomous)

- [x] 01-01: iacm × fork — **SaaS-only** (terraform/ansible = 0 hits). Zero gaps. Relatório: `.planning/phases/01-infra-alignment/gaps-iacm.md`
- [x] 01-02: gitops × fork — **SaaS-only** (sem controller argo/gitops). Zero gaps. Relatório: `.planning/phases/01-infra-alignment/gaps-gitops.md`
- [x] Nenhuma mudança de spec (Ponytail: menor mudança completa = nenhuma). Sem PR de módulo necessário.
- [ ] Fase 2: delivery (ci/cd/pipeline + code) — pronta para execute

## Execução Fase 2 + CI autônomo (2026-12-08)

- [x] 02-01: ci/cd/pipeline × fork — **zero gaps críticos** (CLI é superconjunto). Relatório: `.planning/phases/02-delivery-alignment/gaps-cicd.md`
- [x] 02-02: code (30 nouns) × fork — **9 gaps documentados** (G1 fork = alta prioridade, backlog). Nenhum spec às cegas (golden rule: discover before construct). Relatório: `.planning/phases/02-delivery-alignment/gaps-code.md`
- [x] Workflow GitHub Actions `.github/workflows/gsd.yml` — gate GSD + Ponytail + grafo em CI (Node 24)
- [x] **Milestone 1 COMPLETO** (2/2 fases, 4/4 planos, 100%)

## Continuidade autônoma (2026-12-08)

- [x] PR #1 mergeado (`cedbc42`) — checks verdes (Go 4m34s + GSD 19s)
- [x] Workflow observer `.github/workflows/gsd-observer.yml` — diário 06:00 UTC + push main + manual; alerta issue `gsd-observer` em falha, fecha em recuperação
- [x] Gate em PR `.github/workflows/gsd.yml` (já ativo) + observer = continuidade sem sessão humana
- [x] Observer corrigido: issues desabilitadas no repo → status em `.gsd/observer-status.md` + summary (sem issues). Push do status não redispara (paths-ignore).
- [x] Observer final: issues desabilitadas + main protegido (push do bot bloqueado) → sem issue/commit; alerta = run vermelho + summary + artifact 90 dias.
- [x] Observer VALIDADO em produção: run `48184334746` success (20s), run de push `48184333946` success, artifact `gsd-observer-status` (385 B, expira 2027-03-08)
- [x] PR #5 mergeado (`77f92c2`) — deliver completo, main atualizado
- [x] Issues LIBERADAS no repo (2026-12-08): observer restaurado com alerta por issue `gsd-observer` (label criada) + summary + artifact. `main` segue protegido (sem commit de status).
- [x] **G1 FECHADO**: fork especado (`create repository:fork`, `execute repository:fork_sync`) — descoberta OSS (`app/router/api.go:416-417`) + confirmação API reference SaaS; 100% spec, sem Go.
- [x] **Alerta do observer VALIDADO ponta a ponta**: falha forçada no gate → issue #9 aberta; recuperação → issue fechada automaticamente. Bug corrigido no caminho: etapa pulada (`skipped`) não disparava alerta — condição agora usa `failure() || outcome != success`.

## Validação: CLI é client-only → alvo é server+client (2026-12-08)

- [x] **Tese do usuário CONFIRMADA**: 644 comandos `endpoint` (HTTP) vs 83 `workflow`; zero `net.Listen`/`http.Server`; zero subcomando `server`. É client puro por construção.
- [x] Pedido decomposto em C1 (client, existe), C2 (server lifecycle, **falta**), C3 (embed, inviável/caro). **C2 é a peça certa** — orquestra o OSS oficial, dá alvo de teste grátis.
- [x] `pkg/config/config.go`: campo `Flavor` (`cloud`|`oss`) — base do client para distinguir contratos.
- [ ] **Próximo**: módulo core `server` (start/stop/status/logs) + `oss-e2e.yml` provando o ciclo via CLI.
- [x] **Módulo `server` (C2) criado**: `modules/server/` + `pkg/spec/server.spec.yaml` — `execute server:start|stop`, `get server:status|logs`. Runtime Docker (harness/harness) ou binário gitness. Readiness real via `/api/v1/user` → 401 (200 é SPA, não API). Registrado em harnessapp.go, spec auto-embedado.
- [x] **C2 PROVADO NO CI** (run 48193633600): CLI subiu `harness/harness`, provou `/api/v1` (401/405), coletou logs e derrubou — todos os steps verdes. Dois bugs corrigidos: `no_auth` nos comandos locais, readiness via `net/http` (200 = SPA, não API).
- [ ] **Próximo**: roteamento OSS no client (`flavor: oss` → `/api/v1`, sem `accountIdentifier`).

## GSD Milestone 2 — OSS flavor (2026-12-08)

Fluxo GSD Core seguido: `spec-phase` → `plan-phase` → `execute-phase` → `validate-phase` → `verify-work`.

- [x] **M2 criado**: `.planning/milestones/M2-oss-flavor/ROADMAP.md` — 3 fases, 7 requisitos (REQ-201..207)
- [x] **Fase 1 (OSS client adapter) COMPLETA e VERIFICADA**:
  - `03-CONTEXT.md` (4 decisões + evidência) → `03-PLAN.md` (4 tasks) → `03-01-SUMMARY.md` → `03-01-VERIFICATION.md`
  - `pkg/auth/ossadapter.go`: `ToOSSPath` (reescreve `/code/api/v1`→`/api/v1`, idempotente, recusa Cloud-only e desconhecido), `IsOSSFlavor`, `OSSUnsupportedError`
  - `pkg/client/client.go`: adapter no ponto único + supressão de `accountIdentifier` em oss
  - `Flavor` propagado: `config.Profile` → `auth.ResolvedAuth` → `client`
  - 20 testes; CI 4/4 verde no commit `a01de81`
  - Bug do linter (ST1005) capturado pela verificação e corrigido
- [ ] **Fase 2 (OSS-capable modules)**: `code` operando contra `/api/v1` — próxima
- [ ] **Fase 3 (E2E proof)**: CI com `create repository`/`list repository` reais contra OSS
- [x] **Fase 2 do M2 (OSS-capable modules) COMPLETA com divergências medidas**:
  - `auth login --flavor oss` (token opaco, sem account, http local) → `auth status` rc=0
  - `SetAuthHeader` com Bearer e sem `Harness-Account` em oss
  - `04-DIVERGENCES.md`: OSS exige `parent_ref` (espaço) — decisão pendente do usuário
  - 5 erros reais capturados pelo e2e e corrigidos (escopo flavor, http, path relativo, etc.)
- [ ] **Fase 3 do M2 (E2E proof)**: depende da decisão de espaço (--space | profile | autodiscover)
