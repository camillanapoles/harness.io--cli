---
phase: 5
created: 2026-12-09
kind: workspace-tooling
status: discussed
---

# Discuss 05 — Ponytail upstream plugin no workspace

## Objetivo

Substituir as skills Ponytail vendorizadas em `.gsd/skills/` e copiadas para `.claude/skills/` pelo plugin upstream de Ponytail, clonado no workspace e ativado como plugin de projeto. Manter o GSD Core pinado como framework de fases e preservar os gates/continuidade existentes.

## Decisões

1. **Fonte única:** usar o repositório upstream `DietrichGebert/ponytail`, tag `v5.3.3`, sem manter uma cópia canônica concorrente em `.gsd/skills/`.
2. **Instalação local:** clonar para `.claude/plugins/ponytail` (runtime ignorado pelo Git); `scripts/gsd-install.sh` deve reproduzir a instalação a partir da versão pinada.
3. **Ativação do plugin:** configurar o marketplace local e habilitar `ponytail@ponytail` em `.claude/settings.json`, apontando para o clone do workspace. O host ainda pode solicitar aprovação/trust do plugin.
4. **GSD continua framework:** GSD Core permanece instalado pelo instalador oficial, e discuss/plan/execute/verify/ship e `STATE.md` continuam obrigatórios.
5. **Segurança da migração:** remover cópias antigas de skills somente quando forem idênticas à cópia conhecida; preservar alterações locais e falhar o gate com instrução clara em caso de conflito.
6. **Escopo:** esta é uma fase independente de tooling; não decide a política de espaço OSS nem avança o Milestone 2 fase 3.

## Critérios de aceite

- Clone local é exatamente a tag/version pinada e contém o manifest/plugin e seis skills esperadas.
- Configuração de projeto habilita o plugin do clone local; instalador não usa mais `.gsd/skills/` como fonte nem copia skills para `.claude/skills/`.
- Gate GSD valida clone + manifest + versão + configuração e informa o host/trust como limite quando não houver Claude Code CLI.
- GSD Core continua instalado e o grafo/estado ficam sincronizados.
