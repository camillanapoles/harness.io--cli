---
phase: 6
plan: 01
created: 2026-12-09
status: evidence-audit
---

# Context 06-01 — auditar a prova E2E OSS existente

## Escopo

Reconciliação documental GSD de M2 usando a execução GitHub Actions já concluída `48229273635` (commit `4943eed30a1c1deb38216c9be96c46d22f24b089`). Não reexecutar E2E, não alterar código de produto e não reabrir a política de espaço OSS, já fixada em `.planning/PROJECT.md` INVARIANTE 2b.

## Evidência e limite decisivo

- O job `CLI starts OSS and talks to it` concluiu `success`; os passos Build CLI, CRUD de repositório, criação/listagem de PR, recusa Cloud-only, reinício/persistência, stop e publicação do veredito estão concluídos.
- O workflow do commit testado inclui uma etapa condicional de fork/sync. O artefato publicado chama-se `req205-blocked-by-image`; o próprio workflow escreve `REQ205=blocked-by-image` e declara REQ-205 **UNPROVEN**, porque a imagem `harness/harness:latest` testada vem de release sem a rota `/fork` que existe no source `main`.
- Portanto, job verde não é evidência de REQ-205. Não marcar fork/sync como funcional contra a imagem/release do servidor.
- Os metadados do run confirmam todos os passos como success e o artefato existe. A leitura dos logs e o download do artefato falharam com EOF do serviço de resultados GitHub neste ambiente; a classificação blocked vem do nome do artefato e dos comandos/assertions no workflow versionado naquele commit.

## Decisões travadas

1. A política de seleção/bootstrap de espaço OSS continua decidida; não perguntar nem reabrir.
2. Registrar a prova E2E de REQ-206/207 separadamente do bloqueio de REQ-205.
3. Manter REQ-205 aberto. Uma futura proposta precisa primeiro reconciliar a diferença entre source upstream e a release/imagem realmente distribuída; sem afirmar suporte antes de evidência compatível.
4. Esta auditoria retrospectiva não equivale a afirmar que o run original foi planejado/executado por este plano.
