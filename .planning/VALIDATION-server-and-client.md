# Validação: client-only vs cli-para-server-e-client (2026-12-08)

**Tese do usuário:** `harness.io--cli` é *client*; ele quer que seja **CLI para server e client**. O server é `harness/harness`.

**Veredito: CONFIRMADO.** O repo é client-only por construção, não por acidente.

---

## 1. Evidência: é um client puro

| Métrica | Valor | Leitura |
|---|---|---|
| `handler_type: endpoint` | **644** | comandos que fazem HTTP para fora |
| `handler_type: workflow` | **83** | comandos locais (git clone, diff, template render) |
| `net.Listen` / `http.Server` | **0** (exceto o callback OAuth do SSO) | não há servidor no binário |
| subcomando `server`/`serve`/`daemon` | **0** | não existe |
| módulos | 13 | todos wrappers de API |

**Conclusão:** o binário `harness` só sabe *falar* com um servidor. Nunca *ser* um.

## 2. O que "CLI para server e client" significa (3 camadas)

| Camada | O que é | Existe hoje? |
|---|---|---|
| **C1 — client** | falar com Harness Cloud ou OSS | ✅ sim (mas só Cloud — ver `AUDIT-oss-vs-cloud.md`) |
| **C2 — server lifecycle** | `harness server start/stop/status/logs`, provisionar o OSS local | ❌ não existe |
| **C3 — server embed** | o binário embutir/supervisionar `harness/harness` | ❌ não existe |

O usuário está pedindo **C2 + C3** — e C2 é o que destrava tudo, porque dá um alvo real e grátis para testar o CLI contra (resolve o problema do probe: nada de depender do SaaS pago).

## 3. Por que C2 é a peça certa (e não C3 primeiro)

- **C2 é barato e honesto:** orquestrar o container/binário oficial do OSS (`docker run harness/harness` ou `./gitness server`) é coordenação, não reimplementação.
- **C3 é caro:** embutir ~500k linhas de Go do `harness/harness` no binário do CLI é inviável e acopla dois produtos com ciclos de release distintos.
- **C2 já resolve a dor:** com `harness server start`, o CLI ganha um alvo de teste local, grátis, e o usuário ganha o fluxo "sobe o server, usa o client".
- **Ponytail:** a menor mudança completa que entrega o pedido é C2. C3 seria inventar produto novo sem necessidade provada.

## 4. Bloqueio de execução real (não de plano)

Para C2 funcionar de verdade, é preciso **rodar o servidor**:

- sandbox do agente: **sem** `go`, **sem** `docker`, **sem** root → não sobe o OSS aqui
- CI (GitHub Actions): **tem** Docker → já provamos que o container sobe (`oss-compat.yml`, status=running)

Ou seja: **C2 pode ser construído aqui e validado no CI**, não no sandbox.

## 5. Plano proposto (C2 primeiro)

1. Módulo core `server` com comandos declarativos:
   - `create server` / `get server` / `execute server:start` / `execute server:stop` / `get server:status` / `get server:logs`
2. Backend: detecta Docker (`docker`) e/ou binário local (`GITNESS_*`), imagem `harness/harness`, porta 3000, volume.
3. `harness server start --flavor oss` grava o profile apontando para `http://localhost:3000` com `flavor: oss`.
4. Workflow CI `oss-e2e.yml`: sobe o server via o **próprio CLI**, roda `create repository`/`list repository` contra `/api/v1`, prova o ciclo completo.
5. Só depois: especar os módulos OSS (`code`→`/api/v1`, `pipeline` parcial).

## 6. Estado do que já foi iniciado

`pkg/config/config.go` ganhou o campo `Flavor` (`cloud`|`oss`) — base para o client distinguir os dois contratos. **Não commitado ainda**; continua na próxima sessão junto com o módulo `server`.

---

## 7. C2 IMPLEMENTADO E PROVADO NO CI (2026-12-08)

Workflow `.github/workflows/oss-e2e.yml` — run `48193633600`, **todos os steps verdes**:

| Step | Resultado |
|---|---|
| Build CLI | ✅ |
| `server:status` antes de subir | ✅ (nenhum runtime ativo) |
| **`server:start` (via CLI)** | ✅ subiu `harness/harness` |
| `server:status` depois | ✅ detecta container + API |
| Contrato `/api/v1` | ✅ **401, 405, 405** — API real respondendo |
| Comando Cloud contra OSS | ✅ (falhou como esperado — documenta o trabalho restante) |
| `server:logs` | ✅ |
| `server:stop` (via CLI) | ✅ |
| `server:status` depois | ✅ reporta parado |

**O CLI agora sobe, inspeciona e derruba o servidor Harness Open Source** — sem conta, sem Cloud, sem custo.

### Dois bugs reais encontrados pelo caminho
1. **`no_auth` ausente**: `server:start` falhava com `not logged in` — o gate de auth roda antes do handler, e comando local não deve exigir sessão. Corrigido com `no_auth: true` nos 4 comandos.
2. **Readiness**: `curl` retornando 200 não prova API no ar — o OSS serve a SPA em qualquer path. Só `401`/`405` em `/api/v1/*` prova. Implementado com `net/http` (sem depender de curl no host).

### O que falta (próxima fase)
Rotear os comandos para o contrato OSS quando `flavor: oss` (`/code/api/v1/repos` → `/api/v1/repos`, e não enviar `accountIdentifier`). Base já posta: campo `Flavor` em `pkg/config`.
