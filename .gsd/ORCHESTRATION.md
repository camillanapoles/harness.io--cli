# ORCHESTRATION — modelo de anexo (instrução + memória para o GSD)

> Este é o "anexo" do projeto: como o harness-cli **deve** ser orquestrado. Instrução normativa + memória de decisões. Lido junto com `GSD.md` e `STATE.md`.

## 1. Instrução (como orquestrar)

### 1.1 Papéis (agentes GSD × domínios Harness)

| Agente GSD | Responsabilidade | Domínio Harness |
|---|---|---|
| `gsd-discuss-phase` | Capturar decisões antes de planejar | Escopo do módulo (core vs module) |
| `gsd-plan-phase` | Decompor em planos de contexto fresco | `pkg/spec/<m>.spec.yaml` + `modules/<m>/` |
| `gsd-execute-phase` | Executar em ondas (Ponytail ativo) | Specs, Go, help.txt, testes |
| `gsd-verify-work` | Caminhar pelo construído, corrigir | `task check:specs`, `go test`, `harness get noun` |
| `gsd-ship` | PR + arquivar fase | GitHub PR, CODEOWNERS |
| `gsd-autonomous` | discuss→plan→execute por fase | Só com plano validado (GSD.md Regra 3) |
| `gsd-graph` (skill) | Perguntar pelo grafo antes de ler arquivos | `.gsd-graph/graph.v1.json` |

### 1.2 Gates (nenhuma fase pula)

1. **Gate de entrada:** `scripts/gsd-verify.sh` passa (GSD + Ponytail presentes).
2. **Gate de plano:** `PLAN.md` da fase aprovado antes de `execute`/`autonomous`.
3. **Gate de verificação:** `task check:specs` + testes do módulo passam; `gsd-graph sync` rodado.
4. **Gate de ship:** PR respeita PR scope (módulo **ou** core) e CODEOWNERS.

### 1.3 Fluxo de conhecimento (doc → knowledge → CLI)

```
docs/*.md + README + AGENTS + *.spec.yaml
        │  gsd-graph sync (offline, determinístico)
        ▼
.gsd-graph/graph.v1.json  (371 nós, 80 triplas, citações com arquivo:linha)
        │  gsd-graph ask / why / query
        ▼
decisões de fase (discuss/plan) com citação
        │  spec + código + teste
        ▼
harness <verb> <noun>  (CLI entrega o conhecimento)
```

### 1.4 Alinhamento Harness OSS

- **Fork:** `camillanapoles/harness-IaCM-infra-workspace-agentic` (fork de `harness/harness`, `cnmfs/main`) — referência para IaCM (`iacm.spec.yaml`), GitOps (`gitops.spec.yaml`), CI/CD (`ci/cd/pipeline.spec.yaml`), code (`code.spec.yaml`).
- **harness-docs-kb:** privado (403) — metodologia-base pendente. Quando liberar: `gsd-graph sync --corpus <kb>` e revisão deste anexo.
- **Produção incremental autônoma:** uma fase = um incremento verificável. Sem big-bang. Cada incremento atualiza `STATE.md` + grafo.

### 1.5 Ponytail como softskill (como compõe)

- Ponytail (`full` por padrão) roda **dentro** de cada fase de execute: menor diff completo, stdlib antes de dependência, sem abstração não pedida, teste pequeno para lógica não-trivial.
- Níveis: `lite` (nomeia a opção menor), `full` (regras), `ultra` (questiona o pedido). Troca: `/ponytail lite|full|ultra`.
- Ponytail: clone upstream pinado em `.claude/plugins/ponytail`, habilitado via `.claude/settings.json`; seis skills e hooks vêm dessa tag. O host pode solicitar trust/aprovação dos hooks.
- REA (`morluto/rea`, release auditada 7.0.0): habilitado no marketplace GitHub via `.claude/settings.json`, com pacote `rea-agents` selecionado pelo manifest upstream. A skill `reverse-engineer-anything` diz para **não** usar REA em arquitetura normal de um source repo completo; use-o quando a pergunta exige binário/artefato fechado, comportamento não explicado pelo source ou runtime autorizado. Nunca inferir permissão para executar o alvo a partir da permissão de ler o source.
- GSD continua responsável por fase/gate; Ponytail influencia o tamanho/método da implementação; REA coleta evidência em escopo de inspeção autorizado.

## 2. Memória (decisões registradas)

| Data | Decisão | Motivo |
|---|---|---|
| 2026-12-08 | Core + Graph instalados; Pi/Loop/Browser/Path sob demanda | Menor completo (Ponytail); resto sem uso imediato |
| 2026-12-08 | Ponytail como softskill, sem sobrescrever `AGENTS.md` | `AGENTS.md` do repo é o guia Harness; Ponytail é camada de execução |
| 2026-12-08 | `.gsd/` commitado; `.gsd-graph/` e runtime `.claude/` gitignored | Continuidade versionada, runtime regenerável |
| 2026-12-08 | harness-docs-kb tratado como bloqueio, não inventado | Repo privado (403); base temporária = docs do repo + fork público |
| 2026-12-09 | Ponytail 5.3.3 migrado de cópia vendorizada para clone/plugin upstream; `.claude/settings.json` é a única exceção versionada em `.claude/` | Fonte única upstream, tag pinada, plugin de projeto verificável; GSD Core permanece framework |
| 2026-12-09 | REA 7.0.0 conectado via marketplace GitHub `morluto/rea` | Para binário/artefato/runtime autorizado; em source repos completos, seguir a skill e usar análise estática normal |

## 3. Como este anexo evolui

Toda decisão nova entra na tabela de memória com data + motivo. Mudança de instrução exige atualizar `GSD.md` junto. Anexo e regras nunca divergem.
