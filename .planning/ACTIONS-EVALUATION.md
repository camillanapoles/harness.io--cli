# Avaliação: três actions do GitHub Marketplace

Pedido: "knowledge actions improve" com
[awake-action](https://github.com/marketplace/actions/awake-action),
[build-docker-images-using-cache](https://github.com/marketplace/actions/build-docker-images-using-cache) e
[docker-layer-caching](https://github.com/marketplace/actions/docker-layer-caching).

Regra aplicada: **uma action só entra se o problema que ela resolve existir
aqui.** Adotar action por reputação é dívida disfarçada de capacidade.

## 1. `devpolo/awake-action` — **rejeitada como dependência, papel absorvido**

| | |
|---|---|
| Repo | `devpolo/awake-action`, MIT, 170 ★ |
| Último push | **2021-09-21** (4+ anos parado) |
| O que faz | `curl` num URL em cron de 45 min, para não deixar dyno/servidor free dormir |

**Problema que resolve:** um serviço free tier hiberna.

**Esse problema existe aqui?** Não, e o oposto existe. O servidor neste projeto
é `harness/harness` num container Docker **local, efêmero por design** — ele não
hiberna, ele não existe entre execuções. Manter um servidor acordado não é o
objetivo; o objetivo é **estado persistente** (volume salvo, ver
`.planning/PROJECT.md`).

**Por que não como dependência:** action de 2021, uma pessoa, publica sem pin de
commit — supply chain sem manutenção. E `curl` num URL é uma linha de shell.

**Papel absorvido:** o `gsd-observer.yml` já é o "keepalive" do que importa aqui:
continuidade de estado (gate GSD + grafo + issue de alerta) a cada 6 h, com
`workflow_dispatch` para acordar sob demanda. O que precisa estar "acordado" não
é um servidor, é o **registro** de estado.

## 2. `whoan/docker-build-with-cache-action` — **rejeitada; substituída por cache nativo**

| | |
|---|---|
| Repo | `whoan/docker-build-with-cache-action`, MIT, 351 ★ |
| Último push | 2026-12-03 (vivo) |
| O que faz | builda imagem, empurra **cada estágio** para um **registry** e puxa de volta como cache |

**Problema que resolve:** `docker build` sem cache recompila tudo.

**Esse problema existe aqui?** Sim — o `Dockerfile` criado tem dois estágios e
o CI buildaria do zero.

**Por que não:** exige **registry com credencial** (Docker Hub / ghcr com PAT
`write:packages`) para funcionar. Isso introduz um segredo e um serviço externo
para resolver algo que `docker/build-push-action` resolve com
`cache-from/to=type=gha` — cache do próprio GitHub, **sem credencial, sem
registry, sem terceiro**. Adotar a action mais pesada quando a oficial basta é
anti-padrão (ver `docs/ci.md`).

**Substituída por:** `docker/build-push-action@v6` com `cache-from: type=gha` /
`cache-to: type=gha,mode=max` — estágios intermediários são cacheados pelo
backend do GitHub, que é exatamente o `mode=max`.

## 3. `satackey/action-docker-layer-caching` — **rejeitada; mecanismo obsoleto**

| | |
|---|---|
| Repo | `satackey/action-docker-layer-caching`, v0.0.11 |
| O que faz | `docker save`/`docker load` de camadas via `@actions/cache` |

**Problema que resolve:** o mesmo dos outros dois.

**Por que não, tecnicamente:** o mecanismo é **`docker save` + `@actions/cache`**
— serializa imagens inteiras para o cache de artefatos. Consequências:

1. O cache do GitHub tem limite de 10 GB por repositório e **despeja o menos
   usado primeiro**; uma imagem por `save` compete com o cache de `go-build`.
2. `docker save` é I/O puro: em image pequena, o custo de salvar/restaurar é
   maior que o de buildar.
3. A própria action pede `continue-on-error: true` no README — ou seja, ela
   espera falhar.
4. Não usa BuildKit. O backend `type=gha` usa.

**Substituída por:** o mesmo `type=gha` acima, que é o mecanismo moderno que
esta action tenta emular.

## Resultado: o que entrou

| Necessidade | Solução adotada | Por que não as actions do marketplace |
|---|---|---|
| Build de imagem com cache | `docker/build-push-action@v6` + `cache-from/to=type=gha,mode=max` | sem credencial de registry, sem `docker save`, mantido pela GitHub |
| Servidor OSS com estado salvo | volume Docker persistente (`~/.harness/server-data`) + restart provado no e2e | nenhuma action resolve: é persistência local, não keepalive |
| Continuidade entre execuções | `gsd-observer.yml` (cron 6 h + issue) | awake-action é 4 anos parada e faz `curl` |

## Insight

> As três actions resolvem **o mesmo** problema (`docker build` lento) por três
> mecanismos de épocas diferentes: registry (2019), `docker save` (2020) e
> BuildKit `type=gha` (2022). A mais recente é a única sem credencial, sem
> limite de 10 GB e sem `continue-on-error` no README. Quando três ferramentas
> resolvem a mesma coisa, a resposta certa costuma ser "a terceira geração", não
> "as três".

## Anti-padrão registrado

**Não adotar action de terceiro para o que a plataforma já faz nativamente.**
Cada action de terceiro é: um pin a auditar, um autor a confiar, um
`permissions` a conceder, e um ponto de falha fora do seu controle.
