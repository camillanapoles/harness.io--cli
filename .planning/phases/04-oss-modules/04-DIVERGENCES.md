# Divergências Cloud × OSS — medidas no servidor real

Medido no `oss-e2e.yml` contra `harness/harness` de verdade. Nada aqui é suposição.

## 1. Repositório exige espaço (semântica, não path)

| | Cloud | OSS |
|---|---|---|
| Criar repo | `POST /code/api/v1/repos` (org/project no path de query) | `POST /api/v1/repos` com **`parent_ref=<space>` no corpo** |
| Erro sem parent | — | `400 Parent space required - standalone repositories are not supported.` |
| Listar repos | `GET /code/api/v1/repos` | `GET /api/v1/spaces/{space}/repos` **ou** `GET /api/v1/repos` |

**Consequência:** o adapter traduz o path corretamente, mas o corpo precisa de `parent_ref`. O default do OSS é o espaço `default` (criado no primeiro login).

**Correção proposta (fase seguinte):** em `flavor: oss`, o `create repository` injeta `parent_ref` do escopo do profile (ou `default`), igual o fork já faz explicitamente.

## 2. Paths relativos

Alguns specs declaram `v1/orgs/...` **sem barra inicial** (`pipeline.spec.yaml:527`). O adapter agora reconhece e recusa com a razão correta (`TestToOSSPathRejectsRelativeCloudPaths`).

## 3. O que **funciona** contra o OSS hoje (provado)

| Comando | Resultado |
|---|---|
| `harness execute server:start` | ✅ sobe o OSS |
| `harness auth login --flavor oss` | ✅ grava profile (token opaco aceito, http liberado) |
| `harness auth status` | ✅ reporta perfil e URL sem reclamar do http |
| `harness list repository` | ⚠️ chega ao OSS (não mais "unrecognized"), mas o path `/repos` ainda não lista: OSS quer `/spaces/{space}/repos` |
| `harness list pipeline` | ✅ recusa com razão clara (Cloud-only) |
| `harness create repository:fork` | ⚠️ chega ao OSS, exige `parent_ref` válido |

## 4. Por que não "consertar" agora
Requer decisão de produto: com `flavor: oss`, qual espaço usar por padrão? Opções:
- **(a)** `--space` flag explícita, erro se ausente (previsível)
- **(b)** espaço do profile (`--space` no login), com default `default`
- **(c)** auto-descoberta do primeiro espaço do usuário

**(b)** é o mais próximo do que o Cloud faz com org/project. Recomendo (b).
