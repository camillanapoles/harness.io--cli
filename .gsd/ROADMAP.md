# Roadmap OpenGSD — matriz deste workspace

Fonte: https://opengsd.net/roadmap (consultado em 2026-12-08). Versões pinadas em `versions.json`.

| Produto | Pacote | Status neste workspace | Comando |
|---|---|---|---|
| **gsd-core** (v1, maduro) | `@opengsd/gsd-core` | ✅ **Instalado** — loop discuss→plan→execute→verify→ship, `gsd-autonomous` | `npx @opengsd/gsd-core --local --claude --profile=core` |
| **gsd-graph** (just launched) | `@opengsd/gsd-graph` | ✅ **Instalado** — grafo local SQLite/vector, citações com linha, multi-hop | `npx -y @opengsd/gsd-graph@0.4.0 sync` |
| **gsd-pi** (v2, ativo) | `@opengsd/gsd-pi` | ⏸️ Disponível sob demanda — agente standalone (6 pilares: baseline, auto seguro, recovery, custo, plataforma, crescimento) | `npx @opengsd/gsd-pi@latest` |
| **gsd-loop** (just launched) | `@opengsd/gsd-loop` | ⏸️ Disponível sob demanda — fila GitHub rotulada → issues/PRs com merge humano | `npx @opengsd/gsd-loop@latest` |
| **gsd-browser** (available) | `@opengsd/gsd-browser` | ⏸️ Disponível sob demanda — automação Chrome (Rust CLI + MCP, 50+ tools) | `npx @opengsd/gsd-browser@latest` |
| **gsd-path** (available) | `@opengsd/gsd-path` | ⏸️ Disponível sob demanda — pipeline em disco `.project/`, 7 fases gated, worktrees isolados | `npx @opengsd/gsd-path --all --project "$(pwd)"` |
| **gsd-workbench** (coming soon) | — | 🔜 Aguardando release — orquestrador desktop + aprovações mobile | — |

## Decisão de fundação (Ponytail: menor completo)

- **Core + Graph instalados agora** porque são o mínimo que entrega o pedido: orquestração por fases (Core) + conhecimento do repo como grafo (Graph).
- **Pi/Loop/Browser/Path sob demanda** — instalar quando a fase exigir (ex.: Path para pipeline gated com worktrees; Loop para fila de issues; Browser para E2E). Não instalar tudo agora: cada um adiciona superfície sem uso imediato.
- **Workbench** ainda não existe — revisitar quando lançar.

## Pilares v2 do gsd-pi (referência para o ciclo ativo)

1. Estabilizar a baseline · 2. Auto mode mais seguro · 3. Recovery & UX · 4. Custo & fricção · 5. Plataforma clara · 6. Crescer deliberadamente.
Estes pilares são o norte do `gsd-autonomous` deste workspace: baseline estável primeiro, automação só com gates.
