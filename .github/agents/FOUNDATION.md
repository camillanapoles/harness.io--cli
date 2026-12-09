# FOUNDATION — o que todo agente precisa saber antes de tocar neste repositório

Este arquivo é **empurrado para os agentes** a cada push em `main` pelo workflow
`agents.yml`. Ele existe porque um agente que não sabe o que este repositório é
vai, com boa intenção, construir a coisa errada.

Fonte canônica: `.planning/PROJECT.md`. Se os dois divergirem, `.planning/PROJECT.md`
vence — mas este arquivo é o que o agente recebe primeiro.

## 1. Este repositório é um CLIENT

Não há servidor Harness aqui. Nunca houve. Nenhum processo deste repositório
escuta numa porta para servir a API Harness.

`harness execute server:start` faz `docker run harness/harness` (ou executa um
binário do servidor já construído). É **orquestração**, não implementação.

## 2. O servidor é `harness/harness`

```sh
docker run -d --name harness-oss -p 3000:3000 -v ~/.harness/server-data:/data harness/harness:latest
```

- Nome canônico: **`harness/harness`**. É o único servidor.
- `github.com/harness/gitness` **apenas redireciona** para ele; o module path
  interno do servidor é detalhe histórico dele, não o nome do produto.
- Este CLI **não importa nada** do servidor (zero ocorrências em nossos `go.mod`).
- O binário do servidor, no nosso vocabulário, é **`harness-server`**
  (`HARNESS_SERVER_BIN`).
- O único caminho que carrega legitimamente o nome antigo é `./cmd/gitness`,
  que existe **dentro** do repositório do servidor.
- Enforcement: `modules/server/naming_test.go` falha o build se a regra quebrar.

## 3. O objetivo é ser server + client

| Camada | Quem faz |
|---|---|
| Falar HTTP com Harness | este CLI (client) |
| Servir a API Harness | `harness/harness` (server) |
| Subir/parar/versionar/montar o servidor | este CLI (`server:*`), delegando ao Docker |
| Persistir estado | volume do container, nunca memória do CLI |
| Reimplementar o servidor | **ninguém. jamais.** |

## 4. Contrato é medido, não inferido

`pkg/auth/osscontract.json` é a fonte da verdade das rotas do OSS, verificada
contra um servidor real em `scripts/verify-oss-contract.py`. Antes de "corrigir"
uma rota, leia esse arquivo.

Três armadilhas que já custaram sessões inteiras:

1. **`GET /api/v1/user/memberships` volta `[]`** para usuário novo do OSS: ele não
   pertence a espaço nenhum. O CLI cria o espaço (`POST /api/v1/spaces`).
2. **Repositório é UM segmento percent-encoded**: `/api/v1/repos/{space}%2F{repo}`.
   A forma com duas barras é 404 de *router*, não "repo inexistente".
3. **HTTP 200 nunca prova nada**: a SPA do OSS responde 200 HTML a qualquer path
   desconhecido. Prontidão = 401/405 em `/api/v1/user`.

## 5. Regras de operação

| Regra | Detalhe |
|---|---|
| Gate antes de qualquer trabalho | `./scripts/gsd-verify.sh` |
| Um workflow por evento | `pr.yml` é o único de `pull_request` |
| Nenhum resultado vive só em log | annotation, artifact ou arquivo versionado |
| Código Go em inglês | `misspell` não entende português (ver `.gsd/GSD.md` §9) |
| Docs em português | é onde a comunicação com o dono do projeto vive |
| Commits em inglês | histórico do repositório |

## 6. Onde está o resto

| Assunto | Arquivo |
|---|---|
| Invariantes completos | `.planning/PROJECT.md` |
| Regras GSD + Ponytail | `.gsd/GSD.md` |
| Contrato HTTP do OSS | `pkg/auth/osscontract.json` |
| CI/CD e anti-padrões | `docs/ci.md`, `.planning/CI-CONTRACT-AUDIT.md` |
| Actions avaliadas e rejeitadas | `.planning/ACTIONS-EVALUATION.md` |
| Estado atual | `.planning/STATE.md` |
