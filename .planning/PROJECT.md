# PROJECT — a fundação que não muda

> **Este arquivo é a fonte da verdade sobre O QUE este repositório é.**
> Se uma sessão futura, humana ou agente, estiver em dúvida sobre o objetivo,
> a resposta está aqui e em nenhum outro lugar. Não reescreva as seções
> marcadas como **INVARIANTE** sem que o dono do projeto peça.

## INVARIANTE 1 — este repositório é um CLIENT

`camillanapoles/harness.io--cli` é um **cliente**. Sempre foi.

Ele fala HTTP com um servidor Harness. Ele **não contém** um servidor Harness.
Não existe, e nunca existiu, um servidor nativo dentro deste repositório.

A confusão que isto resolve, e que já custou sessões inteiras de trabalho:

| O que as pessoas acham | O que é verdade |
|---|---|
| "Este repo tem um server, é só rodar" | **Não tem.** O comando `execute server:start` não inicia código deste repositório: ele faz `docker run harness/harness` ou executa um binário `gitness` já existente. É um *orquestrador de container*, não um servidor. |
| "O estado atual do repo serve a API" | **Não serve.** Nenhum processo deste repositório escuta em porta alguma para servir API Harness. |
| "Sem Cloud não dá para usar" | **Dá**, com o Harness Open Source: `harness/harness` em Docker. |
| "`harness auth login` valida contra o Cloud" | Só se o perfil for Cloud. Com `--flavor oss`, a validação é local contra o servidor OSS que você apontar. |

**Consequência prática:** para qualquer teste que precise de um servidor, é
obrigatório subir `harness/harness`. Nenhum teste pode assumir um servidor
embutido, e nenhum documento pode sugerir que existe um.

## INVARIANTE 1b — o nome é `harness/harness`. `gitness` não é o nome

Existe **um** servidor: `github.com/harness/harness`. Não existe um segundo
projeto chamado "gitness" que possa ser confundido com ele.

| O que se ouve | A verdade |
|---|---|
| "clone o gitness" | O repositório é `harness/harness`. `github.com/harness/gitness` apenas **redireciona** para ele. |
| "o module path é gitness, então o projeto é gitness" | O `go.mod` **do servidor** ainda declara `module github.com/harness/gitness`. É um detalhe interno dele, não o nome do produto nem o nosso. |
| "importe github.com/harness/gitness no CLI" | **Não.** Este CLI não importa nada do servidor. Zero ocorrências em nossos `go.mod`. |
| "o binário do servidor é gitness" | No nosso vocabulário é `harness-server`. A única menção legítima a `gitness` é o caminho `./cmd/gitness` **dentro** do repositório do servidor. |

**Regra:** em código, docs, specs, workflows e mensagens, o nome é
`harness/harness`; o binário construído é `harness-server`
(`HARNESS_SERVER_BIN`). Escrever o nome antigo como se fosse o servidor é o
mesmo erro de fundação que dizer que este repo tem servidor.

**Uma exceção, e ela não é negociável:** o servidor lê sua configuração de
variáveis de ambiente com prefixo `GITNESS_` — medido em
`harness/harness/types/config.go`, onde as tags `envconfig` são literais e não
existe prefixo `HARNESS_`. Citar `GITNESS_REDIS_ENDPOINT` não é "usar o nome
antigo do servidor": é a **única** forma de configurá-lo. Renomear essas
variáveis faria o servidor ignorá-las em silêncio, que é pior que o nome errado.

| Contexto | Correto | Errado |
|---|---|---|
| Nome do repositório/servidor | `harness/harness` | "gitness" |
| Binário que construímos | `harness-server` | "gitness" |
| Variável de ambiente do servidor | `GITNESS_REDIS_ENDPOINT` | nada — é o nome real |
| Caminho dentro do servidor | `./cmd/gitness` | nada — é o caminho real |

O guard (`modules/server/naming_test.go`) aplica exatamente esta distinção: ele
apaga os prefixos `GITNESS_*` antes de julgar a linha, e falha se a linha
chamar o servidor pelo nome antigo.

**Isso não pode mais ocorrer.** Um teste-guarda verifica que nenhum arquivo
versionado apresente `gitness` como nome do servidor (ver
`modules/server/naming_test.go`).

## INVARIANTE 2 — o servidor é `harness/harness`, montado com cache salvo

```
        ┌──────────────────────────┐         ┌──────────────────────────┐
        │  harness.io--cli         │  HTTP   │  harness/harness (OSS)   │
        │  ESTE repositório        │ ──────► │  imagem Docker oficial   │
        │  papel: CLIENT           │ /api/v1 │  papel: SERVER           │
        └──────────────────────────┘         └──────────────────────────┘
                 "server:start"                    "docker run harness/harness"
                 orquestra ──────────────────────►  é o servidor de verdade
```

O servidor é a imagem oficial `harness/harness`, montada com:

- **cache salvo** — o volume de dados (`--data`, mapeado para `/data`) persiste
  espaços, repositórios e tokens entre execuções. Sem ele, cada `server:start`
  recria um servidor vazio e o espaço `default` precisa ser recriado (o CLI faz
  isso sozinho, mas o estado se perde);
- **recuperação contínua** — o CLI verifica `GET /api/v1/spaces/{space}` a cada
  invocação e recria o espaço se ele não existir (404). Um perfil antigo ou um
  diretório de dados apagado se auto-recuperam.

## INVARIANTE 2b — como o espaço OSS é escolhido (DECIDIDO, não reabrir)

Em flavor OSS, repositórios vivem num **espaço**. A escolha foi feita,
implementada e testada. Não é uma pergunta em aberto.

**Modelo:** o espaço é do *profile*, como `org/project` é no Cloud — com
descoberta e recuperação automáticas. Isto é a opção (b), enriquecida com o que
a medição exigiu.

Ordem de precedência, do mais para o menos autoritativo
(`pkg/auth/ossspace.go`, `PickOSSSpace`):

| # | Critério | Por quê |
|---|---|---|
| 1 | `--space` explícito no `auth login` | um pedido explícito vence; se o servidor recusar, o erro aparece em vez de ser mascarado |
| 2 | espaço pessoal (identifier == UID do usuário) | é onde repositórios caem num servidor recém-criado |
| 3 | espaço chamado `default` | o nome convencional |
| 4 | o único espaço do usuário | sem ambiguidade possível |
| — | nenhum dos acima | **não adivinha**: devolve o motivo e pede `--space` |

Duas correções que a medição impôs e que qualquer resposta a esta pergunta
precisa respeitar:

- **Bootstrap (REQ do servidor):** usuário novo do OSS não pertence a espaço
  nenhum (`memberships = []` — medido). Sem criar o espaço, o primeiro
  `list repository` retorna 404 e o primeiro `create` retorna 405, erros que
  parecem permissão e não são. O CLI cria o `default` na primeira necessidade e
  trata `409` como sucesso.
- **Auto-verificação:** um espaço configurado é verificado por invocação
  (`GET /api/v1/spaces/{space}`). Só um `404` explícito prova ausência; `401`,
  `403` e `405` significam "existe, esta requisição não pode". Um perfil escrito
  antes do espaço existir se auto-recupera.

**Por que não a opção (a) `--space` obrigatório:** quebraria o fluxo principal
(o que o dono do projeto pediu: `harness list repository` funcionar contra o
servidor que o CLI acabou de subir) e transformaria uma decisão de
infraestrutura em erro de digitação recorrente.

**Por que não a opção (c) "primeiro espaço":** com mais de um espaço, "primeiro"
é ordem de API, não intenção — imprevisível de forma silenciosa. A regra acima
só aceita "o único espaço" quando realmente existe um único.

Testes: `pkg/auth/ossspace_test.go` (7 casos), `pkg/auth/ossspacebootstrap_test.go`
(6 casos). E2E real: `oss-e2e.yml` cria, lê e lista contra `harness/harness`.

## INVARIANTE 3 — o objetivo é ser server + client

O objetivo declarado pelo dono do projeto:

> **`harness.io--cli` deve ser o SERVIDOR do `harness/harness` + o CLIENT.**

Isto significa, em ordem de prioridade:

1. **Client** (existe): falar o contrato HTTP do Harness Open Source, com flavor
   `oss`. Ver `pkg/auth/osscontract.json` — o contrato medido, versionado e
   verificado em CI.
2. **Server** (existe, mas é orquestração): prover a experiência de "subir o
   servidor" a partir do próprio CLI (`harness execute server:start`,
   `server:stop`, `server:status`, `server:logs`), delegando o processo real ao
   `harness/harness` em Docker. Isto **não é** embutir um servidor; é ser a
   interface que monta, versiona, faz cache e recupera o servidor.
3. **Nunca** reimplementar o servidor Harness em Go dentro deste repositório.
   Seria duplicar um produto com ciclo de release próprio e nenhum ganho.

O que "ser server + client" **não** autoriza: adicionar código de servidor
HTTP que responda à API Harness. Se um dia isso for pedido, é uma mudança de
fundação e precisa ser decidida explicitamente, não inferida.

## INVARIANTE 4 — 100% open source, zero Cloud obrigatório

- Alvo: `harness/harness` (Apache-2.0), self-hosted, via Docker.
- Nenhum fluxo pode **exigir** o Harness Cloud pago.
- Perfis Cloud continuam funcionando (`flavor: cloud`, o padrão) — mas são
  opcionais, nunca pré-requisito.
- Nenhuma credencial de Cloud é necessária para CI, testes ou uso local.

## INVARIANTE 5 — um perfil OSS nunca pode ser acusado de falhar por um check Cloud

Medido no job `OSS End-to-End` (run `48218224967`, commit `27bebcc`):

```
auth login --flavor oss   → rc=0
auth status               → rc=1
```

A tabela do `auth status` mostrava Profile/API/User verdes e então:

```
Account:  GET /ng/api/accounts/: not available in Harness Open Source
Org:      skipped
```

### Contrato

- Um perfil OSS verifica **somente** o que o OSS tem: perfil carregado, formato
  do `APIUrl`, e identidade via `GET /api/v1/user`.
- `account` / `org` / `project` **não existem** no OSS. O status os marca como
  `skipped` e retorna antes de qualquer código Cloud — nunca os consulta.
- `checkErrors` deve retornar `nil` para um perfil OSS com credencial válida.
  O adapter (`auth.OSSUnsupportedError`) já recusa `/ng/api/*` por desenho; o
  status não deve nem chegar a perguntar.
- Exibição: `skipped` renderiza `- not applicable`, nunca um ✗ vermelho.

### Insight

A branch de flavor cobria só a checagem de **usuário**. Account/org/project
seguiam o fluxo Cloud e pediam `/ng/api/accounts/` a um servidor que só serve
`/api/v1`. O 404 resultante abortava o status inteiro — então o CLI aprovava no
login e reprovava a si mesmo no comando seguinte.

### Anti-padrão

- **Tratar "não aplicável" como "quebrado".** Um ✗ vermelho ao lado de três ✓
  verdes não significa "esta dimensão é ausente", significa "seu perfil está
  quebrado". Use `- not applicable`.
- **Corrigir só o caminho que falhou visivelmente.** O `User` estava verde; o
  defeito estava nos três checks seguintes, que nunca tinham sido exercitados
  contra um servidor OSS real.
- **Depurar por log de job.** O endpoint de logs retorna EOF neste ambiente: o
  `run()` do e2e truncava em 3 linhas e escondia exatamente a linha que falhava.
  Emita o output como **annotations** (`::notice`), que voltam pelo API.

### Gate

- `modules/core/auth/status_oss_test.go` — servidor falso que só responde
  `/api/v1/user`; falha se qualquer requisição `/ng/` for tentada, e falha se
  `checkErrors` não for `nil`.
- `OSS End-to-End` (`oss-e2e.yml`) — `auth status` é passo bloqueante desde a
  Fase 2.

## INVARIANTE 6 — fork é o único recurso do `code` que depende da versão do servidor

Medido no job `OSS End-to-End` (run `48227520929`, commit `e171487`):

```
POST /api/v1/repos/default%2Fe2e-repo/fork      → 404 page not found
GET  /api/v1/repos/default%2Fe2e-fork           → 404 Not Found
GET  /api/v1/repos/default%2Fe2e-repo           → 200
```

Duas 404 diferentes na mesma saída significam coisas opostas:
`404 page not found` é o chi não encontrando a **rota**; `404 Not Found` é a rota
existindo e o **recurso** não. A primeira linha diz que aquele servidor não tem
`/fork`; a segunda só diz que o fork não foi criado.

### Contrato

- `POST /api/v1/repos/{ref}/fork` e `/fork-sync` existem em
  `harness/harness` — `app/router/api.go`, sob `r.Route("/v1", …)`, sem
  condicional de flag. **Não** há `CODE_FORK_ENABLED` no servidor: a nota que
  dizia isso em `code.spec.yaml` estava errada e foi removida.
- `server:start` sobe `harness/harness:latest` por padrão, e `latest` é um
  rótulo móvel: **a versão que o e2e mede não é a versão que este repositório lê
  no código-fonte.** A rota existe no `main`; a imagem em uso não a tem.
- **Não se sabe desde quando a rota existe.** O clone usado para ler o servidor
  é raso (`--is-shallow-repository` = true, `rev-list --count HEAD` = 1), então
  `git log -S` só enxerga um commit e sua data (`2026-12-08`) é o snapshot, não
  a origem. Qualquer data atribuída à entrada da rota no main é artefato do
  clone. Para datá-la: `git fetch --unshallow` (bloqueado neste sandbox) ou
  consultar a API do GitHub.
- `repository:fork` e `repository:fork_sync` só podem ser chamados com
  `body_fn` + `no_fields: true`, porque os nouns `fork`/`fork_sync` descrevem a
  **resposta**. `create_strategy: set-fields` validava os `--set` contra esses
  campos de exibição e rejeitava `parent_ref` no cliente, sem nunca fazer a
  requisição.
- `parent_ref` é o **espaço onde o fork nasce**, não o repositório de origem
  (que vem na URL). `branch_commit_sha` é o sha atual do **upstream**.

### Insight

REQ-205 não estava "faltando cobertura": os dois comandos eram **incalável**.
O primeiro run falhou porque `--set parent_ref` morria na validação de campo; o
segundo porque os body fns se chamavam `createForkBody` e o registro esperava
`createForkBodyFn`. Só depois de os dois serem corrigidos o erro virou o que
sempre foi — o servidor não ter a rota.

### Anti-padrão

- **Ler "404" como uma coisa só.** `page not found` (rota ausente) e
  `Not Found` (recurso ausente) levam a correções opostas.
- **Confiar no código-fonte para julgar o que um servidor em execução faz.** O
  source tem a rota; a imagem `latest` do dia pode não ter. Registre o digest ou
  a versão junto com o resultado.
- **Escopar um gate para o módulo que interessa e continuar chamando-o de
  "build ok".** O preflight rodava `go build` só em `modules/har`, então dizia
  `preflight-gobuild_ok` enquanto `modules/code` não compilava.
- **Nomear função e registro de forma diferente.** `createForkBody` vs
  `createForkBodyFn` custou uma rodada inteira de CI.

### Gate

- Os artifacts do e2e passam a publicar a identidade do servidor
  (`server-<runtime>|<imagem>`) e o veredito de build (`build-<slug>`), porque
  log de job e corpo de artifact são ilegíveis neste ambiente.
- Um passo de fork só pode ser considerado prova de REQ-205 se
  `POST /fork` retornar algo diferente de `404 page not found`. Um 400 com
  mensagem do servidor já prova que a rota existe.

## Como isto se aplica ao trabalho

| Situação | Aplicação |
|---|---|
| Preciso de um servidor para testar | `docker run harness/harness`, com volume persistente |
| Preciso que o teste dure entre execuções | volume `--data`, nunca `--rm` sem volume |
| Encontrei um 404/405 do servidor | leia `pkg/auth/osscontract.json` antes de supor permissão |
| Vou adicionar um endpoint | ele existe no OSS? confirme em `app/api/openapi/*.go` do `harness/harness` |
| Vou "consertar" o servidor aqui dentro | **pare.** O servidor não está aqui. |
| Um comando falha logo após outro passar | o flavor não cortou o caminho Cloud; ver INVARIANTE 5 |
| Documentação de referência | `harness-docs-kb` (privado, 403 deste ambiente) → fallback: docs do repo + `harness/harness` |

## Referências

- Servidor: https://github.com/harness/harness (Apache-2.0, imagem `harness/harness`)
- Contrato medido: `pkg/auth/osscontract.json` (fonte da verdade de rotas)
- Auditoria de CI: `.planning/CI-CONTRACT-AUDIT.md`
- Regras de CI: `docs/ci.md`
- Estado: `.planning/STATE.md`
