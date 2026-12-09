# CI/CD: contrato, cache e continuidade

Este documento explica **por que** o CI tem a forma que tem. Um YAML sem
justificativa vira folclore na primeira pessoa que precisar mudá-lo.

## A regra

> Um pull request dispara **um** workflow. Um push em `main` dispara o que
> publica. Nada mede a mesma coisa duas vezes.

## A ordem: barato primeiro, caro só no sucesso

Lint e Specs são os dois checks mais baratos do PR (18s e ~20s) e são os que
mais pegavam erro: um import não usado, um comentário realinhado, um arquivo
fora do gofmt. Testes e contrato não conseguem dizer nada de útil sobre uma
árvore que nem formata direito — pagar por eles antes disso é desperdício.

```
changes → lint (gofmt+vet+build+golangci) → specs → test / contract
                                        ↘ debt (informativo, nunca bloqueia)
```

Cada etapa posterior declara `needs:` sobre as anteriores, então uma falha de
lint **impede** teste e contrato de rodarem. O PR fica vermelho em ~40s com o
arquivo e a linha nomeados, em vez de ~4min depois de tudo ter rodado.

### Antes de empurrar

```bash
scripts/preflight.sh          # gofmt + vet + build  (~6s)
scripts/preflight.sh --full   # + testes
task preflight                # o mesmo
```

O script é o mesmo que o job `Lint` roda no CI, de propósito: uma única
definição de "limpo", para "passou local" e "passou no CI" não divergirem. Ele
roda como step do próprio job de lint (e não como job separado) porque o
toolchain já está instalado ali — um segundo job pagava um segundo setup-go
pelos mesmos três checks.

### O que foi removido do caminho crítico

O job de lint rodava **dois** linters: o gate (18s) e um relatório de dívida
pré-existente (36s, porque recompilava o golangci-lint). O relatório agora é o
job `debt`, fora do caminho crítico e permitido a falhar. O gate ficou com a
única pergunta que ele deve responder: *este branch introduziu um problema?*

## Estrutura atual

| Workflow | Dispara em | Faz |
|---|---|---|
| `pr.yml` | `pull_request` | mede o impacto, prepara o toolchain uma vez e roda lint/test/specs em paralelo |
| `image.yml` | `push: main`, `workflow_dispatch` | builda a imagem Docker com cache `type=gha` |
| `ci.yml` | `push: main` | build, testes, specs |
| `gsd.yml` | `push: main` | gate GSD + Ponytail, grafo |
| `oss-contract.yml` | `push: main` (paths de contrato) | verifica `pkg/auth/osscontract.json` contra o servidor |
| `oss-e2e.yml` | `workflow_dispatch` | CLI sobe o servidor e conversa com ele |
| `gsd-observer.yml` | `schedule`, `push: main` | continuidade autônoma, alerta por issue |
| `post-merge.yml`, `release*.yml` | `push: main` depois do merge | validação de release |
| `changes.yml` | `workflow_call` | gate de impacto reutilizável |

### O custo por tipo de mudança

| O que mudou | Jobs que rodam | Antes |
|---|---|---|
| só `**.md` | 1 (detect, ~10 s) | 4 |
| Go | detect + build | 4 |
| `.gsd/**` | detect + gate | 4 |
| `pkg/auth/**` | detect + build + contract | 5 |
| `pkg/auth/**` | (e2e só sob demanda) | 5 |

## Anti-padrões (não reintroduzir)

| Anti-padrão | Por que | O que fazer |
|---|---|---|
| Um YAML por pergunta | O número de workflows cresce com o número de perguntas e o custo cresce **multiplicado**: cada um paga checkout, setup e container próprios, e nenhum sabe do outro. | Job condicional dentro de `pr.yml`. |
| `concurrency.group: ${{ github.workflow }}-${{ github.ref }}` | `github.workflow` é o **nome do arquivo**. Cinco arquivos = cinco grupos = zero cancelamento entre eles. | `group: pr-${{ github.ref }}` — um grupo por *tipo de trabalho*. |
| Dois workflows medindo a mesma coisa | Dois medidores da mesma verdade divergem, e a divergência consome tempo de depuração em dobro. | Um medidor; o contrato fica num arquivo versionado. |
| Readiness por HTTP 200 | A SPA do OSS responde 200 a qualquer path (inclusive inexistente). 200 não prova nada. | `401`/`405` em `/api/v1/user`. |
| Cachear resultado de `go test` | Cachearia flakiness junto com o sucesso. | Cachear só `go-build` (determinístico por conteúdo). |
| Redis para continuidade | Efêmero, externo e concorrente com o que o GitHub já guarda (cache imutável + artifacts de 90 dias). | Artefato versionado + issue de alerta. |
| Action de terceiro para o que a plataforma já faz | Cada uma é um pin a auditar, um autor a confiar e um `permissions` a conceder. As três actions avaliadas em `.planning/ACTIONS-EVALUATION.md` resolvem o mesmo problema por mecanismos de 2019–2020; `type=gha` já é o de 2022. | `docker/build-push-action` + `cache-from/to: type=gha`. |
| Adotar executor que não roda aqui | `gh-aw` e afins não instalam neste ambiente (download bloqueado). CI em que não se confia é pior que CI simples. | Implementar os princípios: intenção declarada, contrato verificado, resultado durável. |

## Cache: onde e por quê

| O que | Chave | Por que é seguro |
|---|---|---|
| módulos Go | `setup-go` com `go.sum` | conteúdo das dependências |
| **cache de compilação** (`GOCACHE`) | `go-build-<os>-hash(**/*.go, go.mod, go.sum, Taskfile.yml)` | determinístico por conteúdo: compilar o mesmo código produz o mesmo cache |
| `bin/` | mesma chave do build | reconstruído sempre que as fontes mudam |
| build Go | `go-build-${{ hashFiles('**/*.go','go.sum','go.mod') }}` | determinístico por conteúdo |
| GSD Core | `gsd-core-${{ hashFiles('.gsd/versions.json') }}` | versão pinada |
| binário | `bin/` no mesmo cache do build | recompila quando o hash muda |
| camadas Docker | `type=gha` com `mode=max` | cache imutável, sem credencial, estágios intermediários inclusos |

Nada é cacheado que dependa de tempo, rede ou aleatoriedade.

### Por que `setup-go: cache: true` não bastava

`setup-go` cacheia os **módulos baixados**. O custo dominante é outro:
**compilar** o mesmo conjunto de arquivos a cada execução. Isso vive em
`GOCACHE` (`~/.cache/go-build`), que o `setup-go` não toca. Medido neste
repositório: 700+ arquivos Go em `pkg/`, `modules/` e `cmd/`.

O cache é invalidado por `**/*.go`, `go.mod`, `go.sum` e `Taskfile.yml` — ou
seja, uma mudança em documentação, spec comment ou workflow **não** recompila o
mundo.

### Pipeline com cache, não só build

| Fase | Cache | Chave |
|---|---|---|
| módulos | `setup-go` | `go.sum`, `modules/har/go.sum` |
| compilação + binário | `actions/cache` em `GOCACHE` + `bin/` | hash das fontes |
| imagem Docker | `buildx type=gha` (`mode=max`) | conteúdo das camadas |
| GSD Core | `actions/cache` | `.gsd/versions.json` |

Cada camada invalida por **conteúdo**, nunca por tempo.

### Medição real (não estimativa)

Run `48208683728`, quatro jobs em paralelo:

Antes: um job `Build, test, specs` de **68 s** (21 s de testes), tudo em série.

Depois: cinco jobs independentes, todos a partir do mesmo `detect`.

```
detect (5s)
  ├─ setup     build + publica binários
  ├─ lint      golangci-lint
  ├─ test      go test ./... -race
  ├─ specs     task check:specs
  ├─ gate      GSD + Ponytail
  └─ contract  contrato OSS
```

### O que a medição mostrou (e o que quase deu errado)

Primeira versão: `specs` dependia do artefato de binários do `setup`. Medido
em 7 jobs: **makespan 117 s — pior que os 84 s do job único**.

| Job | Começou | Terminou |
|---|---|---|
| Setup | +8 s | +68 s |
| Specs | **+71 s** | +117 s |

O motivo: `upload-artifact` mais `download-artifact` custam ~25 s, e serializar
`specs` atrás de `setup` somou espera em vez de removê-la. O artefato
economicava um `task build` (~20 s) e custava mais que isso.

**Regra que ficou:** artefato entre jobs é para inspeção humana e para o que
não pode ser reconstruído, nunca para transporte de binário que o consumidor
pode recompilar mais barato do que baixar.

`specs` passou a compilar por conta própria e o caminho crítico virou o mais
longo entre jobs independentes, não a soma de dois.

### Resultado final medido

| Configuração | Makespan |
|---|---|
| Job único, série | 84 s |
| 7 jobs, `specs` atrás do artefato | **117 s** (pior) |
| 7 jobs, todos independentes | **74 s** |

O gargalo restante é `Unit tests` (56 s, `-race` em todo o repositório), e ele
não é cacheável: `-count=1` existe justamente para não reaproveitar resultado.
Paralelizar testes por pacote seria o próximo ganho, mas só com dados — a
distribuição de tempo por pacote ainda não foi medida.

**Limite honesto:** em chave de cache **fria** o `GOCACHE` não ajuda; ele paga
da segunda execução com as mesmas fontes. É por isso que a chave é por conteúdo
e não por commit — commits que mexem só em docs reaproveitam o build inteiro.

**Custo aceito conscientemente:** `lint` e `test` compilam por conta própria em
vez de esperar os binários do `setup`. Isso troca cache compartilhado por
paralelismo — e o cache de compilação os alimenta, então a troca é favorável.

## Continuidade (o estado não mora em memória)

Três camadas, porque uma só falha silenciosamente:

1. **Arquivo versionado** — `.gsd/STATE.md`, `.planning/STATE.md`, este contrato
   em `pkg/auth/osscontract.json`. Lido em qualquer clone, sem serviço no ar.
2. **Artifact** — `oss-contract-report.txt`, `gsd-observer-status.md` (30 e 90
   dias). Diagnóstico sem re-executar.
3. **Sinal acionável** — o observer abre issue com label `gsd-observer` ao
   falhar e a fecha na recuperação. Falha de continuidade não pode depender de
   alguém olhar uma aba.

## Como adicionar um job

1. Ele mede algo que nenhum outro job mede? Se não, é job dentro do existente.
2. Qual área o invalida? Adicione o filtro em `pr.yml → changes`.
3. Ele precisa de Docker? Se sim, considere se `contract` já responde.
4. Ele escreve algum resultado? Se sim, escreva um arquivo — o que só existe em
   log não sobrevive ao dia seguinte.
