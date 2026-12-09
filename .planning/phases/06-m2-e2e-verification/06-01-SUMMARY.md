---
phase: 6
plan: 01
completed: 2026-12-09
status: completed
---

# Summary 06-01 — auditoria da prova E2E OSS

## Resultado

- Run `48229273635` (`4943eed30a1c1deb38216c9be96c46d22f24b089`) concluiu o job E2E com status `success`.
- A prova de CRUD de repository/PR, recusa explícita de comando Cloud-only sem credencial Cloud e persistência após restart satisfaz os critérios da Fase 3 (REQ-206/207) definidos no workflow.
- REQ-205 **continua aberto**. O artefato do run é `req205-blocked-by-image`; no workflow testado, o passo explícito registra `REQ205=blocked-by-image`/`UNPROVEN`: a rota `/fork` existe no source `main`, mas não na release que forneceu a imagem `harness/harness:latest` usada pelo teste. Fork/sync não foi provado contra essa imagem.
- `.planning/PROJECT.md` INVARIANTE 2b continua sendo a decisão normativa para seleção de espaço; nenhum item a reabre.
- Atualizados roadmap e estados para mostrar Fase 3 concluída, Fase 2 parcial e M2 ainda não concluído. A evidência foi auditada retrospectivamente; o run original não foi executado segundo este plano.

## Limites

`gh run view --log` e download do artefato retornaram EOF no serviço de resultados. Foram usados os metadados/steps/artifact do run e a lógica do workflow existente no SHA do run para evitar interpretar sucesso agregado como sucesso de REQ-205. Nenhum servidor foi iniciado nesta sessão.
