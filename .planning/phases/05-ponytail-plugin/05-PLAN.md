---
phase: 5
plan: 01
created: 2026-12-09
status: approved
---

# Plan 05-01 — Ponytail como plugin upstream de workspace

## Escopo aprovado

Fazer a integração mínima para substituir a cópia vendorizada pelo clone do plugin Ponytail, preservando o GSD Core e os gates de CI.

## Tasks

### T1 — Ajustar fonte de versão e documentação normativa
- Fixar tag upstream em `versions.json`.
- Atualizar `.gsd/GSD.md`, `AGENTS.md`, `ORCHESTRATION.md` e o estado para descrever clone/plugin em vez de skills canônicas locais.
- Registrar a exigência de aprovação/trust do host como comportamento do Claude Code, não simular ativação durante CI.

### T2 — Instalar checkout e ativar no projeto
- Modificar `scripts/gsd-install.sh` para instalar GSD Core/Graph e clonar/validar Ponytail em `.claude/plugins/ponytail` na tag pinada.
- Adicionar `.claude/settings.json` com marketplace local do clone e plugin habilitado.
- Fazer migração segura das seis skills copiadas anteriormente; não remover customização local silenciosamente.

### T3 — Atualizar gate e remover duplicação
- Alterar `scripts/gsd-verify.sh` para validar o checkout upstream, sua versão e configuração de ativação.
- Remover as skills Ponytail vendorizadas de `.gsd/skills/`, mantendo apenas a licença/atribuição necessária no clone upstream.
- Atualizar checks e referências de CI/documentação que dependem de caminhos antigos.

### T4 — Verificar e sincronizar
- Rodar instalador, gate, validação JSON e diff checks.
- Sincronizar e reparar GSD Graph; registrar o resultado e limites de validação (sem host Claude Code neste ambiente).
- Atualizar `.gsd/STATE.md` e `.planning/STATE.md`; manter M2 fase 3 pendente até haver decisão de espaço e plano aprovado.

## Verificação prevista

- `scripts/gsd-install.sh`
- `scripts/gsd-verify.sh`
- Validação JSON do `.claude/settings.json` e `package.json`/manifest do checkout
- `scripts/gsd-graph-sync.sh`, `gsd-graph repair`, `git diff --check`

## Limites

Sem Claude Code CLI no sandbox: a configuração de projeto e o clone podem ser verificados, mas a aceitação/trust do plugin pelo host precisa ser completada ao abrir o workspace no Claude Code. Sem Go/Docker: nenhuma alegação de testes de produto ou E2E OSS.
