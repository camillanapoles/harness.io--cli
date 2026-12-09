# GSD — Fundação e Continuidade (harness-cli)

> Regras do workspace. Todo agente (humano ou IA) que entra neste repo lê este arquivo primeiro, depois `STATE.md`, depois `ORCHESTRATION.md`.
> Roadmap oficial: https://opengsd.net/roadmap — matriz de produtos em `ROADMAP.md`.

## 1. O que está instalado (verificado)

| Plugin | Versão pinada | Como instalar | Verificar |
|---|---|---|---|
| GSD Core (`@opengsd/gsd-core`) | `1.24.0` | `scripts/gsd-install.sh` → `npx @opengsd/gsd-core --local --claude --profile=core` | `scripts/gsd-verify.sh` |
| GSD Graph (`@opengsd/gsd-graph`) | `0.4.0` | `npx -y @opengsd/gsd-graph@0.4.0 sync` | `gsd-graph status` |
| Ponytail upstream plugin | `5.3.3` (`v5.3.3`) | `scripts/gsd-install.sh` → clone `.claude/plugins/ponytail`, habilitado em `.claude/settings.json` | `scripts/gsd-verify.sh` |
| REA (`morluto/rea`) | `7.0.0` auditado | `.claude/settings.json` → marketplace GitHub + `rea@rea` habilitado; marketplace escolhe pacote `rea-agents` exato | Gate valida configuração; ativação/MCP ainda requer host Claude Code |

**Regra 1 — Sessão começa com a fundação verificada.** Rode `scripts/gsd-verify.sh` antes do trabalho. Se o Core/Ponytail local faltar, `scripts/gsd-install.sh`; para ativar Ponytail/REA no host Claude Code, aprove o marketplace/plugin quando solicitado. Não trate configuração estática como prova de que o host já iniciou o MCP.

**Notas de segurança/privacidade:** Ponytail tem hooks de ciclo de vida; o ledger grava métricas localmente em `~/.config/ponytail/band/` por padrão; webhook opcional permanece vazio. REA inicia um MCP local com permissões do host e pode expor operações de execução, debugger, browser, rede ou escrita dependendo da ferramenta. Para análise de source completo, siga a própria skill REA: use ferramentas estáticas normais e não execute alvo; use ferramentas REA somente dentro da autorização explícita do alvo/ação. REA 7.0.0 requer Node ≥22.23.4.

**Regra 2 — Interoperabilidade.** GSD decide *o quê e quando* (fases). Ponytail decide *como* (menor mudança completa). REA fornece técnicas de engenharia reversa quando o alvo/permissão exigem evidência especializada. Os três respeitam `AGENTS.md` e os gates GSD; REA não substitui análise estática comum de um source repo completo.

## 2. Loop de fases (GSD Core)

```
discuss → plan → execute → verify → ship   (uma fase por vez, artefatos em .planning/)
```

- **discuss** (`gsd-discuss-phase`): decisões antes do plano. Sem decisão, sem plano.
- **plan** (`gsd-plan-phase`): decompor em planos que cabem numa janela de contexto fresca. Artefato: `PLAN.md` por fase.
- **execute** (`gsd-execute-phase`): ondas paralelas, cada executor com contexto limpo. Ponytail ativo aqui.
- **verify** (`gsd-verify-work`): caminhar pelo que foi construído; diagnosticar e corrigir antes de declarar pronto.
- **ship** (`gsd-ship`): PR, arquivar fase, próxima.

**Regra 3 — `gsd-autonomous` só após plano validado.** `gsd-autonomous` (discuss→plan→execute por fase, sem pausa) só roda quando: (a) `ROADMAP.md` existe e fases estão ordenadas, (b) cada fase tem `PLAN.md` aprovado, (c) `scripts/gsd-verify.sh` passa. Sem isso, é `gsd-plan-phase` manual.

## 3. Mapeamento Harness (metodologia do repo)

| Fase GSD | Domínio Harness CLI | Onde |
|---|---|---|
| specs | 20 `*.spec.yaml`, 725 comandos, gramática `harness <verb> <noun>` | `pkg/spec/`, `docs/verbs.md`, `docs/verb-arch.md` |
| plan | decompor por módulo; PR core vs module (CODEOWNERS) | `AGENTS.md` § PR scope |
| gitops | Argo CD agents, apps, clusters, ApplicationSets | `modules/gitops/`, `gitops.spec.yaml` |
| cicd | pipelines, executions, logs SSE, approvals | `modules/pipeline/`, `ci.spec.yaml`, `cd.spec.yaml` |
| continuidade | STATE + grafo + verify | `.gsd/STATE.md`, `.gsd-graph/`, `scripts/gsd-verify.sh` |

**Regra 4 — Spec-driven primeiro.** Novo recurso = novo `*.spec.yaml` + `modules/<m>/<m>.help.txt` + `ModuleInit`. Não inventar caminho custom de comando. Descoberta sempre antes de construção: `harness get module <m>`, `harness get noun <n>`, `harness <verb> <noun> --help`.

**Regra 5 — PR scope.** PR é de módulo **ou** de core, nunca os dois. Core = tudo exceto `modules/<m>/**` e `pkg/spec/<m>.spec.yaml`. Novo módulo é mudança de core (wiring em `harnessapp.go`).

## 4. Conhecimento (knowledge → CLI)

- Fonte: `README.md` + `AGENTS.md` + `docs/*.md` (14 arquivos, ~25k palavras) + `pkg/spec/*.spec.yaml`.
- Grafo: `.gsd-graph/graph.v1.json` (371 nós, 80 triplas, offline, zero-cloud). Regenerar: `scripts/gsd-graph-sync.sh`.
- Índice humano: `.gsd/knowledge/README.md`.
- **Regra 6 — Pergunta sobre o projeto vai pelo grafo primeiro** (`gsd-graph ask` / `why` / `query`), só depois lê os arquivos. É o ponto de economia de tokens do GSD Graph.

## 5. Harness OSS (fork) e harness-docs-kb

- Fork público: `camillanapoles/harness-IaCM-infra-workspace-agentic` (fork de `harness/harness`, branch padrão `cnmfs/main`). É a referência de IaCM/GitOps/CI/CD open-source para alinhar specs deste CLI.
- `harness-docs-kb`: **privado (HTTP 403)** — não acessível neste ambiente. Não inventar conteúdo dele. Enquanto bloqueado, a base de metodologia é: (a) docs deste repo, (b) fork IaCM público, (c) roadmap OpenGSD. Quando o acesso for liberado, sincronizar `.gsd/knowledge/` com o KB e registrar em `STATE.md`.

**Regra 7 — Produção incremental autônoma.** Cada ciclo GSD entrega uma fase verificável (spec + teste + doc), sincroniza o grafo, atualiza `STATE.md`. Nada de big-bang.

## 6. Continuidade (memória entre sessões + observer autônomo)

1. Entrada: `GSD.md` → `STATE.md` → `ORCHESTRATION.md` → `gsd-graph status`.
2. Saída: atualizar `STATE.md` (o que foi feito, o que falta, bloqueios), `gsd-graph sync`, commit.
3. `STATE.md` é a única memória obrigatória. `.planning/` guarda fases do milestone ativo. `.gsd-graph/` é regenerável (gitignored).
4. **Observer autônomo** (`.github/workflows/gsd-observer.yml`): roda diariamente (06:00 UTC), a cada push em `main` e sob demanda. Instala do zero, roda o gate e sincroniza o grafo. Alerta em 3 camadas: issue `gsd-observer` (abre/atualiza em falha, fecha em recuperação) + job summary/artifact `gsd-observer-status` (90 dias) + run vermelho. A condição de alerta cobre etapa falha **e** etapa pulada (`failure() || outcome != success`) — validado de ponta a ponta. A continuidade não depende de sessão humana ativa.
5. **Gate em PR** (`.github/workflows/gsd.yml`): todo PR instala do zero e valida gate + grafo. Complementa o `ci.yml` (Go: build/test/check:specs).

## 7. Comandos do workspace

```sh
scripts/gsd-install.sh      # instala GSD Core + Graph + Ponytail (idempotente)
scripts/gsd-verify.sh       # gate: Core + Ponytail + grafo, config REA e interoperabilidade
scripts/gsd-graph-sync.sh   # sincroniza o grafo de conhecimento
```

## 8. O que NÃO fazer

- Não copiar arquivos de `agents/`/`commands/` do GSD Core à mão — usar o instalador (`npx @opengsd/gsd-core`).
- Não sobrescrever `AGENTS.md` do repo com o `AGENTS.md` upstream do Ponytail — o plugin é habilitado a partir do clone local `.claude/plugins/ponytail`; este `AGENTS.md` continua sendo a regra do workspace.
- Não commitar `.gsd-graph/` (regenerável) nem runtime de `.claude/`; exceção: `.claude/settings.json` versionado para habilitar o plugin do workspace.
- Não rodar `gsd-autonomous` sem plano validado (Regra 3).

## 9. CI/CD incremental (custo e cache)

O CI deve rodar **só o que a mudança afeta**, e nunca dois runs do mesmo workflow na mesma ref.

- `concurrency: {group: workflow-ref, cancel-in-progress: true}` em todo workflow.
- `paths:` por workflow: `ci` só em Go/specs; `gsd` só em `.gsd`/`.planning`/scripts.
- Cache: `.claude/gsd-core` por `versions.json`; `~/.cache/go-build`+`bin/` por hash dos `.go`.
- `changes.yml` é o portão de impacto reutilizável (`workflow_call`) com outputs `go|gsd|oss|docs`.
- Regra: não desligar o `oss-e2e` para economizar — ele pegou 5 bugs reais. Filtrar, não remover.

## §0 INVARIANTE DE FUNDAÇÃO — leia antes de qualquer trabalho

> Este repositório é um **CLIENT**. Não há server nativo aqui, nunca houve, e
> nenhum processo deste repo responde a chamadas da API Harness.
>
> O **servidor é `harness/harness`** (imagem Docker oficial), montado pelo
> `harness execute server:start` com volume de dados persistente (cache salvo) e
> recuperação contínua do estado.
>
> **Objetivo:** `harness.io--cli` deve ser **o servidor do harness/harness + o
> client** — orquestrando, montando, cacheando e recuperando esse servidor, não
> reimplementando-o.
>
> A declaração completa, com a tabela de equívocos que isto resolve, está em
> `.planning/PROJECT.md`. Este é o arquivo que **não muda**.

Quando estiver em dúvida sobre onde uma responsabilidade mora:

| Pergunta | Resposta |
|---|---|
| Falar HTTP com Harness? | Aqui (client). |
| Servir a API Harness? | No `harness/harness`. Nunca aqui. |
| Subir/parar/versionar o servidor? | Aqui (`server:*`), delegando ao Docker. |
| Persistir estado entre execuções? | Volume do container, não memória do CLI. |
| O servidor não tem o espaço/repo esperado? | O CLI recria o espaço; o resto é contrato (`osscontract.json`). |

## §9 Idiomas: onde o português pode e onde não pode

O linter do CI roda `misspell`, que **não entende português**. Ele lê
`persistente` como erro de `persistence` e quebra o build.

| Onde | Idioma | Por quê |
|---|---|---|
| Código Go (identificadores, strings de `fmt.Printf`, mensagens de erro) | **inglês** | `misspell` roda em CI e não negocia |
| Comentários em Go | inglês | mesma regra, e o arquivo fica coerente |
| Documentos (`.planning/**`, `.gsd/**`, `docs/**`, `*.md`) | português | é onde a comunicação com o dono do projeto vive |
| Mensagens de commit | inglês | histórico do repositório |

Regra de bolso: se o texto pode ser lido por uma ferramenta de análise
(linter, compilador, teste), é inglês. Se é lido por uma pessoa em documento,
é português.

## §10 CI/CD incremental e contrato executável

Regra derivada da auditoria de 2026-12-08 (`.planning/CI-CONTRACT-AUDIT.md`):

1. **Um workflow por evento, não por pergunta.** `pr.yml` é o único que escuta
   `pull_request`; os demais rodam em `push: main` ou `workflow_dispatch`. Antes
   eram cinco arquivos, cinco checkouts e cinco containers por push.
2. **`concurrency.group` nomeia o TIPO de trabalho** (`pr-${ref}`, `build-${ref}`),
   nunca `${{ github.workflow }}` — esse valor é o nome do arquivo, então cada
   arquivo cria um grupo isolado e nada é cancelado.
3. **Nada mede a mesma coisa duas vezes.** Dois medidores da mesma verdade
   divergem e consomem tempo de depuração em dobro.
4. **Contrato é arquivo versionado + verificador que falha.** Texto em documento
   não é contrato; falha de teste é.
5. **Nenhum resultado vive só em log.** O serviço de log deste repositório
   responde EOF; todo resultado vai para annotation, artifact ou arquivo.
6. **Cache só do que é determinístico por conteúdo** (módulos Go, `go-build`,
   GSD Core pinado). Nunca resultado de teste — isso cachearia flakiness.
7. **Sinal de prontidão não pode ser HTTP 200** quando a SPA responde 200 a tudo.
