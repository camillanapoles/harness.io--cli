# Auditoria: o CLI é a prática do harness-docs-kb sobre o OSS? (2026-12-08)

**Pergunta do usuário:** o CLI deve ser a *prática* do knowledge base `harness-docs-kb`, rodando 100% sobre o **Harness Open Source** (`harness/harness`), porque a API do Harness Cloud é paga.

**Veredito: NÃO — hoje o CLI não está assim.** Ele targeta a API do Cloud. Prova abaixo, e o que precisa mudar.

---

## 1. Evidência: o CLI é Cloud-first e isto é arquitetural

| # | Evidência | Arquivo |
|---|---|---|
| E1 | A URL padrão de login é **`https://app.harness.io`** | `modules/core/auth/login.go:49`, `loginwizard.go:68,240` |
| E2 | Validação de token usa **`/ng/api/token/validate`** e **`/ng/api/accounts/{id}`** — API do Cloud | `modules/core/auth/login.go:401,408` |
| E3 | O cliente anexa **`accountIdentifier`** a toda request | `pkg/client/client.go:421-423` |
| E4 | 196 paths em `/gateway/...` + 110 em `/ng/...` — prefixos do gateway do Cloud | `pkg/spec/*.spec.yaml` |
| E5 | `code` usa **`/code/api/v1/...`** (gateway Cloud). O OSS serve **`/api/v1/...`** (`app/router/api_router.go:27` + `api.go:159`) | `pkg/spec/code.spec.yaml` |
| E6 | SSO vai por **`mcp.harness.io/cli`** | `modules/core/auth/sso.go:30` |
| E7 | Auth de cluster: `id.harness.io` | `modules/core/auth/sso.go:40` |

**Conclusão E1-E7:** o mesmo path que funciona no Cloud (`/gateway/code/api/v1/repos`) **não existe** no OSS (`/api/v1/repos`). Não é configuração — é contrato de API divergente.

## 2. O que o OSS realmente expõe

Do fork `camillanapoles/harness-IaCM-infra-workspace-agentic`:

- `app/router/api_router.go:27` → `const APIMount = "/api"`
- `app/router/api.go:159` → `r.Route("/v1", ...)` → **`/api/v1/...`**
- `app/router/api.go:416-417` → `POST /repos/{repo_ref}/fork`, `/fork-sync`
- Sobe com `./gitness server .local.env` (porta 3000) ou imagem `harness/harness`
- **Sem** `/gateway/*`, **sem** `/ng/api/*`, **sem** `accountIdentifier`

## 3. Mapeamento de domínio: o que sobrevive no OSS

| Módulo do CLI | Contraparte no OSS | Veredito |
|---|---|---|
| `code` (30 nouns) | `app/api/controller/{repo,pullreq}` | **Compatível** — só muda o prefixo do path |
| `pipeline` (17 nouns), `execution`, `trigger` | `app/pipeline/*`, `app/api/controller/{pipeline,execution,trigger}` | **Parcial** — sem input sets, freeze, approvals, templates do Cloud |
| `ci` (4 nouns) | — (lite-engine é do Cloud) | **Incompatível** |
| `cd` (4 nouns) | — (CD é produto Cloud) | **Incompatível** |
| `iacm`, `gitops` | nada (fase 1 já provou: 0 hits) | **Incompatível** |
| `ccm`, `sto`, `scs`, `governance`, `fme`, `adlc`, `vibeapps`, `aievals`, `kg`, `rt`, `platform`, `core` | — | **Incompatível** (SaaS) |

**Ou seja:** apenas `code` e parte de `pipeline` têm prática possível no OSS hoje. O resto dos 725 comandos é SaaS pago.

## 4. Achado crítico adicional

O repo afirma (README/AGENTS) ser o **Harness CLI 3.0** — e é: o CLI oficial do Cloud. O que o usuário quer é outra coisa: **um CLI do Harness Open Source**, guiado pelo `harness-docs-kb`. São produtos distintos.

Isso não é "bug a corrigir" — é **decisão de produto**. Duas rotas honestas:

- **Rota A (adapter OSS):** manter o CLI e adicionar um modo `--oss`/profile que reescreve `/gateway/code/api/v1` → `/api/v1`, remove `accountIdentifier`, troca auth por token do OSS. Entrega valor imediato com o que já existe; cobertura limitada a `code` + `pipeline`.
- **Rota B (CLI OSS nativo):** novo conjunto de specs contra `/api/v1` puro, auth própria do OSS, e **construir/rodar o servidor OSS** como base de teste. É o que o usuário descreveu ("construção server se necessário").

## 4b. PROVA EMPÍRICA (CI, `harness/harness` rodando)

Executado no GitHub Actions (\`.github/workflows/oss-compat.yml\`), container \`harness/harness:latest\` na porta 3000:

| Path | HTTP | Body | Leitura |
|---|---|---|---|
| `/api/v1/user` | **401** | `{"message":"Unauthorized"}` | **API real** — existe, pede auth |
| `/api/v1/spaces` | **405** | — | **API real** — method not allowed |
| `/api/v1/repos` | **405** | — | **API real** — method not allowed |
| `/api/v1/zzz-control` | 404 | `404 page not found` | controle: 404 funciona |
| `/api/v1/system/info` | 404 | `404 page not found` | não existe no OSS |
| `/code/api/v1/repos` | **200** | `<!DOCTYPE html>` | **SPA frontend, não API** |
| `/gateway/code/api/v1/repos` | 200 | `<!DOCTYPE html>` | **não existe** |
| `/ng/api/accounts` | 200 | `<!DOCTYPE html>` | **não existe** |
| `/zzz-nonexistent-control` | 200 | `<!DOCTYPE html>` | **catch-all confirmado** |

**Interpretação:** o servidor tem catch-all que devolve a SPA (HTML 200) para qualquer path desconhecido. Por isso os 200 em `/code/api/v1`, `/gateway/*` e `/ng/api/*` **não são rotas** — são a SPA. Os únicos paths com comportamento de API são `/api/v1/*` (401/405/404 coerentes).

**Veredito final: CONFIRMADO.** O CLI atual **não funciona** contra o Harness OSS. Não é configuração de URL — os paths não existem.

### Nota de nomenclatura (validado)
### Correção (2025-12-09, do dono do projeto)

**Não usar `github.com/harness/gitness`.** O nome canônico é
**`github.com/harness/harness`** — e o servidor é *esse* repositório.

Medido agora, para não registrar meia-verdade:

| Fato | Medição |
|---|---|
| `github.com/harness/gitness` redireciona | Sim → `full_name: harness/harness` (id `16607898`) |
| `go.mod` do harness/harness declara | `module github.com/harness/gitness` |
| Nossos `go.mod` importam gitness | **Não** (zero import) |
| `cmd/gitness` existe lá | Sim, é o entrypoint do servidor |

Ou seja: o **repositório** chama-se `harness/harness`; o module path Go
*interno dele* ainda diz `gitness`. Isso é detalhe do servidor, não nosso.

**Regra para este repositório:** em código, docs, specs, variáveis de ambiente e
instruções, o nome é **`harness/harness`** e o binário construído é
**`harness-server`**. A única menção legítima a "gitness" é `./cmd/gitness`, que é
o caminho *dentro* do repositório do servidor e não pode ser inventado.

Por que a regra existe: confundir os dois nomes levou a instruções que mandavam
o usuário clonar "gitness", e a documentação passou a sugerir que este repo
continha o servidor. Ele não contém. O servidor é `harness/harness`; o CLI é
client.

## 5. Bloqueios de ambiente para validar de verdade

- `go` **ausente** no sandbox (nem apt: sem root)
- `docker`/`podman` **ausentes** → não dá para subir `harness/harness` localmente
- Rede restrita a github/npm/pypi → `go.dev` bloqueado para baixar Go

**Portanto a validação executável vai para o GitHub Actions** (que tem Go + Docker): subir o OSS, provisionar token/pat, e rodar o CLI contra ele — provando ou refutando a compatibilidade em vez de assumir.

## 6. Próximo passo proposto (aguardando decisão)

1. Workflow `oss-compat.yml` no CI: sobe `harness/harness`, espera `/api/v1/`, roda smoke do CLI (`create repo`, `list repos`, `create pr`) → relatório de compatibilidade real.
2. Com o resultado, escolher Rota A ou B e especar.
3. Alinhar `.gsd/knowledge/` ao `harness-docs-kb` quando o acesso for liberado (segue 403).
