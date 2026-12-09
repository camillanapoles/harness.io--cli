---
phase: 3
name: OSS client adapter
milestone: M2-oss-flavor
created: 2026-12-08
---

# Phase 3 — Context: OSS client adapter

## Goal
Com `flavor: oss` no perfil, o client reescreve o contrato Cloud para o contrato OSS,
sem tocar em cada um dos 20 specs.

## Por que adapter e não reescrever specs (Ponytail)
- 196 paths `/gateway/*` + 110 `/ng/*` + 51 `/code/*`. Reescrever spec a spec = 357 pontos de falha.
- O contrato OSS é **derivável** do Cloud por regra: `/code/api/v1/X` → `/api/v1/X`; sem `accountIdentifier`.
- Um adapter é uma função pura testável. N specs duplicados é dívida permanente.
- **Menor mudança completa:** 1 arquivo + testes, em vez de 20 specs bifurcados.

## Evidência que fundamenta (já coletada)
| Fato | Fonte |
|---|---|
| OSS serve `/api/v1/*` | `app/router/api_router.go:27` (`APIMount="/api"`) + `api.go:159` (`/v1`) |
| OSS **não** serve `/gateway`, `/ng`, `/code` | probe CI: esses paths devolvem a SPA (`<!DOCTYPE html>`) |
| `/api/v1/user` → 401, `/api/v1/spaces` → 405 | probe CI run `48190641019` |
| `code` no Cloud é `/code/api/v1/repos` | `pkg/spec/code.spec.yaml` |
| OSS tem `/api/v1/repos/{ref}/fork` | `app/router/api.go:416` |

## Decisões
1. **Adapter no `pkg/auth`** (junto de `JoinAPIURL`), não no `client`: a reescrita é uma propriedade do perfil/servidor, não da request.
2. **Reescrita por prefixo, não por regex** — determinística e auditável.
3. **Falha explícita** para prefixos sem contraparte: melhor um erro de uma linha que um 200 com HTML da SPA.
4. **`accountIdentifier` sai só em `flavor: oss`** — Cloud continua idêntico (zero regressão).

## Fora de escopo
- Reescrever semântica de corpo (ex.: contratos que só existem no Cloud).
- Mapear `/pipeline/api/*` → OSS (o OSS tem `app/pipeline`, mas o contrato é outro; fase futura).
