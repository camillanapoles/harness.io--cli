---
phase: 4
plan: 01
milestone: M2-oss-flavor
created: 2026-12-08
depends_on: [03-01]
requirements: [REQ-204, REQ-205]
---

# Plan 04-01 — `code` contra o OSS, provado no servidor real

## Tasks

### T1 — Suprimir `Harness-Account` em flavor oss
`pkg/auth/auth.go` `SetAuthHeader` envia `Harness-Account` quando `AccountID != ""`.
Em flavor oss, `AccountID` não existe → não enviar. Sem isso o servidor pode 400.

### T2 — Probe de contrato real no CI
Estender `.github/workflows/oss-e2e.yml`:
1. Subir OSS via `server:start`
2. Criar usuário/token local (endpoint público do OSS: `/api/v1/users` + `/api/v1/user/token`)
3. Gravar profile `flavor: oss`
4. Rodar `harness create repository` / `list repository` / `get repository`
5. Reportar cada resultado em annotation (logs do GH estão com EOF)

### T3 — Documentar divergências
Se um comando falhar por contrato (não por bug), registrar em `04-DIVERGENCES.md` com o payload real. Sem "consertar" spec no escuro.

## Acceptance
- [ ] `list repository` autenticado contra OSS real retorna 200 (ou divergência documentada com payload)
- [ ] Nenhum `accountIdentifier` em request para OSS (prova: URL no erro/log)
- [ ] `harness auth status` funciona em flavor oss
- [ ] CI verde ou falha documentada

## Ponytail
Não reescrever `code.spec.yaml`. Provar primeiro; corrigir só o que o servidor real mostrar quebrado.
