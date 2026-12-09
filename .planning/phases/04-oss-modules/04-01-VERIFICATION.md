---
phase: 4
plan: 01
verified: 2026-12-08
status: PASSED-WITH-DOCUMENTED-DIVERGENCES
---

# Verificação — 04-01

## Critérios do PLAN

| Critério | Evidência | Status |
|---|---|---|
| `list repository` autenticado contra OSS retorna 200 ou divergência documentada | rc=1 404 + `04-DIVERGENCES.md` §1 | ✅ documentado |
| Nenhum `accountIdentifier` em request para OSS | `TestToOSSPath*` + cliente suprime em oss; e2e não viu erro de query | ✅ |
| `harness auth status` funciona em flavor oss | rc=0 no run `48197205847` | ✅ |
| CI verde ou falha documentada | workflow `success`; comandos falham com motivo medido | ✅ |

## Gates

| Gate | Resultado |
|---|---|
| `go test ./...` (inclui 6 novos casos de URL + 20 do adapter) | pass |
| `task check:specs` | pass |
| OSS End-to-End | pass (workflow) — comandos reportam rc medido |
| GSD + Ponytail gate | pass |

## Erros encontrados e corrigidos nesta fase
1. `--flavor` gravava mas `auth.Validate` rejeitava o token opaco → retorno antecipado em oss.
2. `http://localhost:3000` rejeitado como malformado → `ValidateAPIURLForFlavor`.
3. Paths relativos caíam em "unrecognized" → checagem das duas formas.
4. `create repository --set identifier=` era erro real (identifier vem do ctx.id) → documentado.
5. Workflow YAML com heredoc inválido → validação de todos os workflows no gate.
