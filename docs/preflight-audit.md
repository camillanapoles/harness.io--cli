# Auditoria: `gofmt + vet + build (scripts/preflight.sh)`

## O que o passo faz

Roda `scripts/preflight.sh`, que executa 3 (ou 4 com --full) checagens e **para no primeiro erro**:

| # | Check | Comando | O que pega |
|---|---|---|---|
| 1 | gofmt | `gofmt -l .` | formatação (tabs, alinhamento, EOF) |
| 2 | vet | `go vet ./...` (raiz) + `go vet ./...` (modules/har) | printf, struct tags, dead code, shadow |
| 3 | build | `go build ./...` (×2 módulos) | não compila |
| 4 | test | `go test ./... -count=1` (só com --full) | testes |

## Sobreposição com o golangci-lint (o passo seguinte do MESMO job)

| Check nosso | golangci cobre? | Como |
|---|---|---|
| `gofmt -l` | **SIM** | `formatters: goimports` (checa e formata) |
| `go vet` | **SIM** | golangci roda um superset do vet por padrão (govet) |
| `go build` | **PARCIAL** | govet/typecheck pegam erro de compilação |
| 2 módulos | **NÃO** | golangci roda na raiz; `modules/har` fica de fora |

## Veredito

Os checks 1 e 2 são **redundantes** com o golangci-lint que roda em seguida no
mesmo job. O check 3 é redundante na prática (typecheck). O que é
genuinamente **nosso** e o golangci **não** faz:

1. **`modules/har`** — segundo módulo Go, fora do alcance do golangci na raiz.
2. **Fail-fast com causa nomeada** — para no primeiro erro e publica
   `FIRST_FAILURE=<step>` / `GOFMT_FILES=<path>`.
3. **Mesmo script local** (`scripts/preflight.sh`) para o dev rodar antes do push.

## Custo medido

- preflight completo: **5–7 s** (artefato: `preflight-gobuild_ok(7s)`)
- golangci-lint sozinho: ~18 s
- Job de lint inteiro: ~60 s (dominado por setup-go ~22 s + golangci)

## O problema real que o passo criou

`gofmt -l .` na raiz pegou débito **pré-existente**
(`modules/har/pkg/har/configure_npm.go`, desde o commit `562b6e9`) e bloqueou o
PR por algo que o branch não introduziu. Corrigido com `CHANGED_ONLY=1`
(padrão): só arquivos que o branch alterou podem falhar.

## Recomendação

**Manter o passo, mas reduzir ao que é único dele.** A ordem ideal:

1. `gofmt` só nos arquivos do branch (barato, causa nomeada)
2. `vet`/`build` apenas em `modules/har` (o que o golangci não vê)
3. deixar formatação/lint da raiz para o golangci (uma ferramenta, um veredito)

Isso remove ~3 s de trabalho duplicado e elimina a possibilidade de as duas
ferramentas discordarem sobre o mesmo arquivo — que foi fonte de confusão
nesta sessão.
