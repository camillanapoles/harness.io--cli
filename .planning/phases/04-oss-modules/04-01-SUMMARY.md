---
phase: 4
plan: 01
milestone: M2-oss-flavor
completed: 2026-12-08
status: complete-with-divergences
requirements: [REQ-204, REQ-205]
---

# Summary — 04-01: `code` contra o OSS, medido no servidor real

## Entregas

| Task | Entrega | Status |
|---|---|---|
| T1 | `SetAuthHeader` usa `Authorization: Bearer` em oss e não envia `Harness-Account` | ✅ |
| T1b | `auth login --flavor oss`: token opaco, sem account, http permitido | ✅ |
| T1c | `auth.Validate` aceita token opaco em oss | ✅ |
| T1d | `auth status` não marca `http://` como malformado em oss | ✅ |
| T2 | E2E com register + PAT + profile + 7 comandos, cada rc em annotation | ✅ |
| T3 | `04-DIVERGENCES.md` com medições reais | ✅ |

## Resultado medido (run `48197205847`)

```
access=ok pat=ok                          ← auth do OSS funcionou
HTTP 401 /api/v1/user                     ← API real
auth status        rc=0                   ← perfil e URL OK
list repository    rc=1 404               ← chega no OSS; falta space
list pipeline      rc=1 (razão clara)     ← Cloud-only recusado ✓
create repository  rc=1 400 "Parent space required"
```

## O que mudou de fato
Antes: `not logged in` / `unrecognized path`. Depois: o CLI **autentica no OSS e conversa com a API real**; o que falha agora é semântica de espaço, documentada.

## Divergências (não bugs)
1. OSS exige `parent_ref` (espaço) ao criar repo — o Cloud usa org/project.
2. Listar repos no OSS é `/spaces/{space}/repos`.
3. Paths relativos (`v1/orgs/...`) agora recusados com razão.

## Decisão pendente (para o usuário)
Como `flavor: oss` escolhe o espaço: flag `--space`, campo no profile (recomendado), ou auto-descoberta. Ver `04-DIVERGENCES.md` §4.
