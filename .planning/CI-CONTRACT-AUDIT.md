# Auditoria de CI/CD — contratos, deduplicação, cache e continuidade

- **Data:** 2026-12-08
- **Autor:** sessão GSD-autonomous + Ponytail
- **Escopo:** todos os 10 workflows em `.github/workflows/`
- **Insumo medido:** `gh run list` dos últimos 60 runs do repositório

## 1. O sintoma, medido

Cada push neste PR dispara **5 workflows**:

| Workflow | Dispara em | Trabalho real por push |
|---|---|---|
| `ci.yml` | push main + PR (paths Go) | build + `go test ./... -race` + `task build` + `check:specs` |
| `gsd.yml` | push main + PR (paths `.gsd/**`) | instala GSD Core, grafo, gate |
| `oss-compat.yml` | PR (paths) | sobe Docker `harness/harness`, sonda contrato |
| `oss-e2e.yml` | PR (paths) | builda CLI, sobe Docker, roda comandos |
| `oss-probe.yml` | PR (só o próprio yml) + dispatch | sonda contrato |

`oss-compat` e `oss-probe` **medem a mesma coisa**: o contrato HTTP do
`harness/harness` em Docker. Um é a sonda exploratória que virou permanente
(probe), o outro é a comparação Cloud×OSS que já cumpriu o objetivo do M2 Fase 1.

`oss-e2e` sobe o container de novo, com outro nome (`harness-oss` via CLI), e
builda o CLI do zero — trabalho repetido que o CI faz em paralelo no mesmo push.

## 2. Erros de contrato encontrados (workflow ≠ realidade do repositório)

| # | Workflow | Defeito | Evidência |
|---|---|---|---|
| C1 | `*.yml` | `actions/checkout@v7` / `setup-go@v7` **são válidos** | `gh api repos/actions/checkout/releases` → v7.0.1. A dúvida anterior era infundada. |
| C2 | todos | `concurrency` usa `github.workflow` — **grupos diferentes por arquivo**, então os 5 nunca competem entre si; só deduplicam o mesmo arquivo em pushes seguidos | `group: ${{ github.workflow }}-${{ github.ref }}` |
| C3 | `ci.yml` | `go test ./...` inclui `modules/har` (módulo separado) sem `-tags` — passou por sorte, não por desenho | não há `go:build integration` em lugar nenhum |
| C4 | `post-merge.yml`, `release*.yml` | **sem `concurrency`** → deploy concorrente possível em pushes próximos a `main` | auditoria acima |
| C5 | `oss-probe.yml` | ainda tem `paths` só do próprio yml, mas **passou a ser load-bearing** (é a sonda de contrato). Seu resultado deveria alimentar o contrato versionado, não um log | rodado agora, `success`, resultado só em annotation (90 dias) |
| C6 | `oss-e2e.yml` | `oss-e2e` roda mesmo quando `pkg/auth/**` mudou só em comentário (`paths` casa por arquivo, não por impacto) | paths-filter não usado |
| C7 | `changes.yml` | `dorny/paths-filter@v3` + `actions/checkout@v7` — **nunca executado** desde que foi criado. Código de CI não testado não é contrato | `gh run list --workflow changes.yml` → vazio |
| C8 | `gsd.yml` | valida YAML dos workflows com `js-yaml`, mas **não valida ação/versão** — a classe de erro que mais quebra CI | `setup-go@v7` existia, mas nada garantia isso |
| C9 | `gsd.yml` + `gsd-observer.yml` | instalam GSD **do zero** em cada run; o cache existe em `gsd.yml` mas não no observer | observer logs mostram `npm install` completo |

## 3. Decisão Ponytail (o que NÃO fazer)

| Anti-padrão | Por que seria errado aqui | Alternativa adotada |
|---|---|---|
| Migrar para `gh-aw` (GitHub Agentic Workflows) | Não instala neste ambiente (`release-assets.githubusercontent.com` fora da allowlist). Adotar um executor que não roda transformaria CI em fé. | Implementar os **princípios**: intent declarada, contrato verificado, resultado durável em arquivo versionado. |
| Redis como cache de continuidade | Redis é efêmero por natureza; o GitHub já tem cache imutável por chave e artifacts de 90 dias. Um Redis externo **adiciona** um serviço para guardar o que já está guardado. | Histórico de decisões de CI versionado em `.gsd/ci-history/` — legível, auditável, sem infraestrutura. |
| Um YAML por workflow (5 arquivos idênticos) | É a causa raiz do sintoma. | **Um** workflow de PR com jobs condicionais por impacto (`changes.yml`). |
| Manter `oss-compat` e `oss-probe` | Dois medidores da mesma verdade divergem. | `oss-compat` absorve o probe e vira o medidor único. |
| Cachear `go test` resultados | `-count=1` é deliberado; cachear resultados cachearia flakiness. | Cachear só `go-build` (compilação), que é determinístico por conteúdo. |

## 4. Insight

> O custo de CI neste repositório não vem de jobs lentos: vem de **jobs que
> medem a mesma coisa em paralelo e não se conhecem**. `concurrency` só
> deduplica o mesmo arquivo; nada deduplica *arquivos diferentes fazendo o
> trabalho um do outro*. Enquanto cada sintoma (contrato OSS, gate GSD, build Go)
> morar num arquivo próprio, o número de workflows cresce junto com o
> número de perguntas — e o custo cresce multiplicado.

## 5. Plano de correção (ordem de execução)

1. **P1 — `gsd.yml` como um job real de PR**: consolidar em `ci.yml`? Não.
   Primeiro provar a mecânica: `changes.yml` passa a ser chamado por um workflow
   de PR agregador, e `ci`/`gsd`/`oss-*` passam a ter `if:` por impacto.
2. **P2 — `concurrency` com grupo compartilhado** por ref, incluindo cancelamento
   entre o mesmo tipo de trabalho.
3. **P3 — medidor único de contrato**: `oss-compat` absorve `oss-probe`;
   `oss-probe.yml` é removido. O contrato medido é escrito em
   `pkg/auth/osscontract.json` (versionado) e o job falha se divergir.
4. **P4 — `changes.yml` validado de verdade** (é o C7).
5. **P5 — Docker build do CLI** (não existe Dockerfile hoje) + cache de camadas
   para desenvolvimento paralelo server×CLI.
6. **P6 — teste de integração server↔CLI** com `go:build integration` e um
   `httptest` que reproduz o contrato medido (roda sem Docker no CI rápido).

## 6. Estado de execução

| Item | Estado | Entrega |
|---|---|---|
| P1 | **feito** | `.github/workflows/pr.yml` — workflow único de PR com jobs condicionais por impacto |
| P2 | **feito** | `concurrency` por *tipo de trabalho* (`pr-${ref}`, `build-${ref}`, `gate-${ref}`, `e2e-${ref}`, `observer-${ref}`) |
| P3 | **feito** | `pkg/auth/osscontract.json` + `scripts/verify-oss-contract.py`; `oss-compat.yml` e `oss-probe.yml` removidos, absorvidos por `oss-contract.yml`/`contract` |
| P4 | **feito** | `changes.yml` passa a ser executado de fato (via `pr.yml` e como gate reutilizável) |
| P5 | **feito** | `Dockerfile` multi-stage (golang:1.26 → distroless/static) + `.dockerignore` |
| P6 | **feito** | `pkg/auth/osscontract_test.go` — testes sem Docker que falham se código e contrato divergirem |
| C4 | **feito** | `concurrency` adicionado a `post-merge`, `release`, `release-har` |
| C1 | **resolvido** | `checkout@v7`/`setup-go@v7` existem (v7.0.1 / v7.1.0) — a dúvida anterior era infundada |

Baseline medido: **5 workflows por push**. Resultado: **1 workflow por PR**
(`pr.yml`), com jobs que não rodam quando sua área não mudou.

Documentação da decisão e dos anti-padrões: `docs/ci.md`.
