---
phase: 3
plan: 01
milestone: M2-oss-flavor
created: 2026-12-08
depends_on: []
requirements: [REQ-201, REQ-202, REQ-203]
---

# Plan 03-01 — OSS client adapter

## Objective
Quando o perfil ativo declara `flavor: oss`, traduzir o contrato Cloud para o contrato
Harness Open Source no ponto único de montagem de URL, e falhar alto nos casos sem contraparte.

## Tasks

### T1 — `pkg/auth/ossadapter.go` (novo)
- `type OSSPathResult struct { Path string; Supported bool; Reason string }`
- `func ToOSSPath(cloudPath string) OSSPathResult`
  - `/code/api/v1/<resto>` → `/api/v1/<resto>`, Supported=true
  - `/api/v1/<resto>` → inalterado, Supported=true (idempotente)
  - `/gateway/…`, `/ng/…`, `/pipeline/…`, `/ccm/…`, `/fme/…`, `/sto/…`, `/gitops/…`, `/iacm/…`, `/scs/…`, `/adlc/…`, `/pm/…`, `/authz/…`, `/vibe-orchestrator/…`, `/query-service/…`, `/schema-service/…`, `/har/…`, `/audit/…` → Supported=false com Reason legível
- `func IsOSSFlavor(flavor string) bool` (vazio ou "cloud" = falso; "oss" = verdadeiro)

### T2 — Ligar no client (`pkg/client/client.go`)
- Em `buildRequest`, antes de `JoinAPIURL`: se `c.resolved.Flavor == oss`, aplicar `ToOSSPath`; se `!Supported`, retornar erro claro.
- Em `buildRequest`, suprimir `accountIdentifier` quando `flavor: oss` (hoje é sempre adicionado).
- Nenhuma mudança de comportamento quando `flavor` é vazio/cloud.

### T3 — Propagar `Flavor` do config para o resolved
- `pkg/auth` residente: o struct resolved hoje carrega `AccountID`, `APIUrl`. Adicionar `Flavor`.
- `pkg/config/config.go` já tem `Flavor` (commitado).

### T4 — Testes (`pkg/auth/ossadapter_test.go`)
- tabela: 6 casos de reescrita, 3 de recusa, 2 idempotência
- `go test ./pkg/auth/...` verde no CI

## Acceptance
- [ ] `ToOSSPath("/code/api/v1/repos/x")` → `/api/v1/repos/x`
- [ ] `ToOSSPath("/gateway/pipeline/api/pipelines")` → Supported=false, Reason menciona OSS
- [ ] Cloud intocado: `flavor` vazio mantém path e `accountIdentifier`
- [ ] `go build ./...` + `go test ./pkg/auth/...` verdes

## Risks
- `accountIdentifier` pode ser necessário em alguns endpoints OSS? Não — o OSS não tem esse conceito (multi-tenant por espaço). Confirmado no router do fork.
- Assinatura de `Resolved` pode ser usada em N lugares; mudança aditiva (`Flavor` campo novo), sem quebra.

## Ponytail
Uma função pura + 1 ponto de chamada + testes. Sem duplicar specs. Sem tocar em 20 arquivos.
