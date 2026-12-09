---
phase: 4
name: OSS-capable modules
milestone: M2-oss-flavor
created: 2026-12-08
---

# Phase 4 — Context: OSS-capable modules

## Goal
`code` opera contra o Harness Open Source via o adapter da Fase 3, e o resto
falha com clareza (não com HTML da SPA).

## O que a Fase 3 já resolveu
- `/code/api/v1/X` → `/api/v1/X`
- `accountIdentifier` suprimido
- prefixos sem contraparte → erro acionável

## O que **falta provar** (esta fase)
O adapter traduz **path**. Mas o OSS exige:
1. **Auth diferente**: o OSS usa token de usuário local (`Authorization: Bearer <token>`), não PAT do Cloud.
2. **Sem `Harness-Account`** header (o client envia em `SetAuthHeader`).
3. **IDs**: no OSS o repo é identificado por `space/path`, não por `account/org/project/repo`.

## Decisões
1. **Não bifurcar o módulo `code`.** O mesmo spec serve: o adapter cuida do path e o adapter de auth cuida do header. Se algo não puder ser adaptado, a fase seguinte documenta.
2. **Provar com o servidor real no CI**, não com mock: mock prova o que eu acredito, o servidor prova o que é.
3. **Falhar cedo**: se o OSS recusar um formato de corpo, o erro deve dizer qual campo — não "404".

## Risco principal
O contrato de corpo pode divergir (ex.: `create repository` no Cloud aceita `parent_ref`; no OSS também, mas o significado de `parent_ref` é o **espaço**, não org/project). Documentar o que divergir em vez de forçar.
