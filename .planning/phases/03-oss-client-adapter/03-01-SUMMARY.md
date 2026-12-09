---
phase: 3
plan: 01
milestone: M2-oss-flavor
completed: 2026-12-08
status: complete
requirements: [REQ-201, REQ-202, REQ-203]
---

# Summary — 03-01: OSS client adapter

## O que foi entregue

| Task | Entrega | Status |
|---|---|---|
| T1 | `pkg/auth/ossadapter.go` — `ToOSSPath`, `IsOSSFlavor`, `OSSUnsupportedError` | ✅ |
| T2 | `pkg/client/client.go` — adapter no ponto único de montagem de URL + supressão de `accountIdentifier` | ✅ |
| T3 | `config.Profile.Flavor` → `auth.ResolvedAuth.Flavor` → `client` | ✅ |
| T4 | `pkg/auth/ossadapter_test.go` — 20 casos | ✅ |

## Comportamento

```
flavor: oss
  /code/api/v1/repos/r1        → /api/v1/repos/r1        (+ sem accountIdentifier)
  /api/v1/repos                → /api/v1/repos           (idempotente)
  /gateway/pipeline/api/...    → erro acionável (1 bloco)
  /ng/api/accounts             → erro acionável
  /desconhecido                → erro (não adivinha)

flavor vazio/cloud
  comportamento idêntico ao anterior — zero regressão
```

## Bugs/erros encontrados no caminho
1. **ST1005 (staticcheck)**: error string terminava com pontuação. Corrigido separando a orientação como segundo parágrafo sem pontuação final.

## Decisões (Ponytail)
- Adapter no `pkg/auth`, não no `client`: a reescrita é propriedade do perfil/servidor.
- Prefixo explícito, não heurística: o erro nomeia a razão real.
- Recusar desconhecido > adivinhar: a SPA do OSS devolve 200-HTML e pareceria sucesso.

## Não feito (de propósito)
- `/pipeline/api/*` → OSS: contrato diferente; fase futura.
- Semântica de corpo por flavor: fase futura.
