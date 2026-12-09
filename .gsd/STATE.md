# STATE — memória do workspace (atualizar a cada sessão)

Última atualização: 2026-12-09 · Branch: `arena/babe8cd9-harness-io-cli` (base `b5f64e4f29c8a359d98a0d7638d3b5b3dc4cd737`)

## Fundação (concluído)

- [x] GSD Core 1.24.0 instalado localmente (`--local --claude --profile=core`) — verificado em sandbox
- [x] GSD Graph 0.4.0 sincronizado — após esta atualização (2026-12-09): 891 nós, 81 triplas, 56 fontes (corpus `.gsd/`, `.planning/`, `AGENTS.md`, `README.md`, `docs/`); 47 itens permanecem na fila de revisão.
- [x] Ponytail 5.3.3 fornecido pelo clone upstream como plugin de projeto (`.claude/plugins/ponytail`, tag `v5.3.3`); sem skills vendorizadas concorrentes em `.gsd/skills/`
- [x] REA 7.0.0 configurado no workspace via marketplace GitHub `morluto/rea` (`.claude/settings.json`); validação estática passou. Ativação real exige Claude Code host e Node ≥22.23.4 (indisponíveis neste sandbox).
- [x] Regras + continuidade criadas (`.gsd/GSD.md`), roadmap (`.gsd/ROADMAP.md`), orquestração (`.gsd/ORCHESTRATION.md`)
- [x] Gate `scripts/gsd-verify.sh` valida GSD Core + Ponytail + configuração GitHub/versão mínima de REA + grafo
- [x] Conhecimento convertido (`.gsd/knowledge/README.md` + `.gsd-graph/graph.v1.json`)

## Estado atual

- **Milestone 1: concluído** (2/2 fases, 4/4 planos). Alinhamento IaCM/GitOps/CI/CD e code com o fork documentado; G1 fechado.
- **Milestone 2 (OSS flavor): ainda aberto.** Fase 1 concluída; Fase 2 parcial porque REQ-205 (fork/sync) está **UNPROVEN** contra a imagem release (`req205-blocked-by-image`); critérios E2E da Fase 3 (REQ-206/207) passaram no run `48229273635`. Política de espaço já está decidida em `.planning/PROJECT.md` INVARIANTE 2b; não reabrir.
- **Tooling workspace (fase 05): concluído.** Ponytail vem do clone upstream `v5.3.3`; REA `7.0.0` está configurado via marketplace GitHub `morluto/rea`; GSD Core segue como framework. Configuração/artefatos passam o gate, mas o host Claude Code não está disponível neste sandbox.
- **Próximo passo GSD:** discuss/plan do bloqueio REQ-205, descobrindo se o contrato existe na versão de `harness/harness` que o CLI realmente distribui. Sem autonomia/execução antes de plano validado. Depois retomar o objetivo global do projeto, sem confundir plugin install com entrega do produto.
- `harness-docs-kb` continua inacessível (HTTP 403, registrado anteriormente); usar docs deste repo + fonte pública `harness/harness` até acesso ser liberado.

## Próximos passos (continuidade)

1. `scripts/gsd-verify.sh` e `scripts/gsd-graph-sync.sh` após mudanças de docs/config.
2. Confirmar trust e MCP no Claude Code após disponibilizar Node ≥24 (satisfaz GSD Core e REA 7.0.0); o sandbox tem Node 22.22.3 e não tem Claude Code CLI.
3. Abrir GSD discuss/plan focado em REQ-205: reconciliar endpoint `/fork` no source `main` versus ausência na imagem release. Obter escopo e plano validado antes de construir/testar; não reabrir a política de espaço.
4. Manter uso de REA para binários/artefatos ou runtime autorizado; source completo como `harness/harness` deve ser analisado estaticamente (conforme a skill REA).
5. Quando `harness-docs-kb` liberar, sincronizar corpus e revisar conhecimento/plano.

## Ambiente verificado nesta sessão

- Node v22.22.3 / npm 10.9.8. GSD Core 1.24.0 pede Node ≥24; instalou com aviso `EBADENGINE`. GSD Graph pede ≥22. REA 7.0.0 exige Node ≥22.23.4 (runtime abaixo do mínimo neste sandbox).
- GSD Graph: 891 nós, 81 triplas, 56 fontes; após sync, `stale=false`, `projection_stale=false`. Há 47 itens em `review_queue`; mantidos pendentes, sem aceitação em lote.
- Go e `task` não estão disponíveis neste sandbox; build/testes Go devem ser validados no CI ou em máquina com Go (`task build`, `task check:specs`, `go test ./...`).
- `.gsd-graph/` é ignorado (regenerável). `.claude/` é runtime ignorado, exceto `.claude/settings.json`, versionado para habilitar o plugin local.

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
- [ ] **Fase 2 (OSS-capable modules): PARCIAL** — REQ-204 tem evidência de CRUD; REQ-205 fork/sync permanece UNPROVEN contra a imagem release, como registra o veredito `req205-blocked-by-image` no run `48229273635`.
- [x] **Fase 3 (E2E proof REQ-206/207): COMPLETA** — o run `48229273635` prova CRUD repository/PR, recusa Cloud-only sem credenciais Cloud e estado após restart. O mesmo run publica `req205-blocked-by-image`; fork/sync não foi provado. Auditoria em `.planning/phases/06-m2-e2e-verification/`.

- [x] **Fase 2 do M2 — evidência já obtida:** auth OSS, Bearer/header e CRUD têm cobertura. **Gate final ainda parcial** por REQ-205, que a imagem release do run `48229273635` não permite provar (`req205-blocked-by-image`).
- [x] **Fase 3 do M2 (REQ-206/207):** E2E passou no run `48229273635`; veja a auditoria retrospectiva em `.planning/phases/06-m2-e2e-verification/`.
- A antiga nota `04-DIVERGENCES.md` sobre a decisão do espaço foi supersedida por `.planning/PROJECT.md` INVARIANTE 2b. O espaço está decidido; não é blocker.

## Auditoria inicial e continuidade (2026-12-09, antes da migração de plugin)

- GSD Core 1.24.0 instalado neste workspace via `scripts/gsd-install.sh`; Ponytail 5.3.3 ativo com seis skills. Gate `scripts/gsd-verify.sh`: **PASS**.
- GSD Graph sincronizado e projeção reparada: 840 nós, 81 triplas, 55 fontes; grafo sem stale. 45 itens aguardam revisão manual.
- Snapshot histórico antes da auditoria posterior: REQ-205 não tinha sido distinguido do sucesso agregado do E2E. Status atual é `.planning/STATE.md`: Fase 3 (REQ-206/207) passou; M2 aguarda REQ-205, não decisão de espaço.
- Limites desta sessão: Node 22 instalou Core com aviso de engine (requisito ≥24); Go/task/Docker ausentes, portanto sem alegação de build, teste Go ou E2E local.

## Migração Ponytail para plugin upstream (2026-12-09)

- [x] Plano/contexto/summary/verificação: `.planning/phases/05-ponytail-plugin/`.
- [x] Clone local `.claude/plugins/ponytail` na tag upstream `v5.3.3`; `.claude/settings.json` habilita o marketplace/plugin local.
- [x] Instalador e gate atualizados; antigas skills vendorizadas removidas; cópias runtime idênticas migradas sem sobrescrever customizações.
- [x] GSD Core 1.24.0 mantido como framework; `scripts/gsd-verify.sh` e sincronização do grafo passaram.
- [ ] Confirmar trust/ativação do plugin ao abrir Claude Code (host CLI ausente neste sandbox).
- Grafo após remoção das skills duplicadas e atualização dos docs: 867 nós, 81 triplas, 52 fontes; 46 itens permanecem para revisão manual.
- Nota: ledger Ponytail escreve métricas localmente em `~/.config/ponytail/band/` por padrão; webhook permanece opcional/vazio.
