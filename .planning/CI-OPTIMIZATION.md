# Otimização incremental do CI/CD (medida, não suposta)

## Diagnóstico — o problema é real

Dados dos últimos 25 runs neste repositório:

| Workflow | Runs | Média | Total |
|---|---|---|---|
| OSS Compatibility Probe | 7 | 119s | 13.9 min |
| CI (build+test+specs) | 6 | 68s | 6.8 min |
| OSS End-to-End | 6 | 47s | 4.7 min |
| GSD Foundation | 6 | 27s | 2.7 min |
| **Total** | **25** | — | **28.1 min** |

### Defeitos encontrados

| # | Defeito | Custo | Evidência |
|---|---|---|---|
| D1 | **5 workflows disparam em todo PR** (`ci`, `gsd`, `oss-compat`, `oss-e2e`) sem dedupe | cada push roda tudo de novo | `on: pull_request:` sem `paths` em `gsd.yml` |
| D2 | **Sem `concurrency`** — push novo não cancela o run antigo | trabalho obsoleto consome minutos | ausência da chave nos 5 arquivos |
| D3 | **`oss-compat` roda em PR de qualquer coisa** | 119s por run, 9 runs = 18 min | `paths` inclui só `code.spec.yaml` + si mesmo, mas `ci`/`gsd` não têm filtro |
| D4 | **GSD install roda 3× por PR** (gsd, gsd-observer, oss-e2e) | ~20s × 3 | cada workflow instala ponytail+gsd do zero |
| D5 | **Sem cache do GSD/Ponytail** — `npx` baixa o pacote toda vez | rede repetida | `gsd-install.sh` sem cache key |
| D6 | **Sem cache dos binários** — o CLI é compilado 2× (CI e e2e) | ~40s × 2 | `go build` em dois jobs |

## Desenho da solução (Ponytail: menor mudança completa)

### 1. `concurrency` em todos os workflows (cancela obsoleto)
```yaml
concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true
```
**Ganho:** um push novo mata o run anterior em vez de rodar dois.

### 2. Filtros `paths` por workflow (só roda o que mudou)
| Workflow | Deve rodar quando muda |
|---|---|
| `ci` | `**.go`, `go.mod/sum`, `pkg/spec`, `modules/**`, `Taskfile.yml` |
| `gsd` | `.gsd/**`, `.planning/**`, `scripts/gsd-*`, `AGENTS.md` |
| `oss-e2e` | `modules/server`, `pkg/auth`, `pkg/client`, `pkg/spec/{server,code}.yaml` |
| `oss-compat` | `pkg/spec/code.spec.yaml`, si mesmo |

**Ganho:** PR de docs não paga build de Go; PR de Go não paga probe OSS.

### 3. Cache do GSD Core (`actions/cache` em `.claude/gsd-core`)
```yaml
- uses: actions/cache@v4
  with:
    path: .claude/gsd-core
    key: gsd-core-${{ hashFiles('.gsd/versions.json') }}
```
**Ganho:** ~20s → ~2s quando a versão não muda.

### 4. Cache dos binários compilados
```yaml
- uses: actions/cache@v4
  with:
    path: bin/
    key: bin-${{ hashFiles('**/*.go', 'go.sum') }}
```
**Ganho:** e2e não recompila o que o CI já compilou.

### 5. Gate "só o que mudou" (impact analysis)
Job leve que decide o que rodar; jobs pesados dependem dele via `needs`. Evita até *iniciar* o job caro.

## Resultado esperado

| Cenário | Antes | Depois |
|---|---|---|
| PR só de docs | 28 min de workflows | ~0 (nenhum dispara) |
| PR de Go | ci 68s + gsd 27s + e2e 47s + compat 119s | ci 68s + gsd 27s |
| Dois pushes seguidos | 2× tudo | 1× (o primeiro é cancelado) |
| Install GSD repetido | 20s × 3 | ~2s com cache |

## O que NÃO fazer
- Não desligar o e2e: ele pegou 5 bugs reais (auth, http, path relativo, espaço).
- Não cachear artefato de build entre máquinas diferentes sem hash do conteúdo.
- Não usar `paths-ignore` em workflow que é *required check* (o PR ficaria pendente).

---

## Implementado (2026-12-08)

| # | Mudança | Arquivo | Efeito |
|---|---|---|---|
| I1 | `concurrency` (cancel-in-progress) em 4 workflows + changes | `ci`, `gsd`, `gsd-observer`, `oss-compat`, `oss-e2e` | push novo mata o run obsoleto |
| I2 | `paths` filters em `ci` e `gsd` | `ci.yml`, `gsd.yml` | PR de docs não paga build Go |
| I3 | Cache do GSD Core | `gsd.yml` | install ~20s → ~2s |
| I4 | Cache do build Go + `bin/` | `oss-e2e.yml` | e2e reusa binário |
| I5 | `paths` do `oss-compat` mais estreitos | `oss-compat.yml` | probe só quando código OSS muda |
| I6 | **Novo `changes.yml`** (portão de impacto) | reutilizável via `workflow_call` | decide o que rodar em 5s, evita iniciar o caro |

### Como usar o portão
```yaml
jobs:
  changes:
    uses: ./.github/workflows/changes.yml
  heavy:
    needs: changes
    if: needs.changes.outputs.oss == 'true'
```
Disponível mas **não acoplado** aos workflows existentes de propósito: acoplar agora
poderia deixar um check obrigatório "skipped" e travar o PR. O ganho de I1–I5 já
é imediato e sem risco; o portão fica pronto para quando o conjunto de checks estabilizar.
