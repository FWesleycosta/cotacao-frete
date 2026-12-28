# How delivery works

```text
pull request ───────────► CI: lint + tests + image + scan (without publishing)
merge to develop/main ──► CI: lint + tests + scan ─► ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>

PR in kratix-pedidos ───► pedidos/pedidos/servico-cotacao-frete.yaml
(versao)                       │
                               ▼
                  Kratix (Promise servico) generates the manifests
                               │
                               ▼
                  Argo CD (app-cotacao-frete) ─► namespace app-cotacao-frete
```

1. **Pull request**: the `Entrega` pipeline runs lint and the tests (the `lint` and `teste` stages of the Dockerfile) and builds the image, without publishing it. Lint checks the formatting and common errors in the code; if it fails, the log of the "Lint" step shows the file and the command that fixes it. Then the "Análise da imagem" step (Trivy) looks for CRITICAL or HIGH security vulnerabilities that already have a fix, in the image's operating system and in the dependencies; if it finds any, the table in the log shows the package and the version that fixes it, and the way forward is to update the base image in the Dockerfile or the dependency. The **Testes e imagem** job and the **titulo / Título no padrão** check, which checks the PR title, are required to merge into `develop` and `main`.
2. **Merge into `develop` or `main`**: publishes `ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>`. The run summary shows the version to deploy.
3. **Deployment**: in the service's **Delivery › CI/CD pipeline** tab, in the portal, choose the version. The portal opens a PR in kratix-pedidos that changes `versao` in `pedidos/pedidos/servico-cotacao-frete.yaml`.
4. **Kratix**: after the merge, the `servico` Promise generates the manifests with that version.
5. **Argo CD**: the `app-cotacao-frete` Application applies the manifests to the cluster (automatic sync, with `prune` and `selfHeal`).

## Pull request preview

Add the **`preview`** label to a pull request and, in 2 to 4 minutes, it gets an environment of its own:

```text
PR #12 labeled preview ──────► CI (Preview): tests ──► ghcr.io/fwesleycosta/cotacao-frete:pr-12-<sha>
                                         └──► manifests ─► branch ambiente/pr-12
                                                              │
                     ApplicationSet previews ─► app-cotacao-frete-pr-12 ◄┘
                                                              │
                                https://cotacao-frete-pr-12.apps.lab.local
```

- CI comments the address on the PR and updates the environment on every commit.
- The preview uses the same manifests as production, with 1 replica, no HPA or PDB, and with the variables from the request. Databases and buckets are left out, because their credentials only exist in the service's namespace.
- The service must have been deployed once already, because the preview is built from its request.
- Closing the PR, merging it or removing the label deletes everything: the `ambiente/pr-<n>` branch, the Application and the `app-cotacao-frete-pr-<n>` namespace.
- PRs from forks don't get a preview, because they don't receive write permission.
- Each service can have 3 previews open at the same time, so the cluster isn't strained. The oldest PRs keep their slots: the 4th loses the label and gets a comment, and you only need to remove the label from another PR and add it to this one again.
- Each preview has a quota: up to 4 pods, 500m of CPU and 256 Mi of memory requested, and a 512 Mi limit. A container without `resources` gets 10m of CPU and 32 Mi requested and a 128 Mi limit.

## Versions

When a pull request from `release/vX.Y.Z` or `hotfix/vX.Y.Z` is merged into `main`, the `Release` pipeline creates the annotated tag `vX.Y.Z` on the merge commit and the GitHub Release. The notes are the `## [X.Y.Z]` section of `CHANGELOG.md`; without that section, GitHub generates the notes from the pull requests. If the tag or the Release already exists, the pipeline does nothing.

You open releases and hotfixes from the portal, in the service's **Delivery › CI/CD pipeline** tab:

- **Open the release**: creates `release/vX.Y.Z` from `develop`, with the `CHANGELOG.md` draft built from the titles of the changes, and opens the draft PR to `main`.
- **Open the hotfix**: creates `hotfix/vX.Y.Z` from `main`, with the next patch version and what it fixes in `CHANGELOG.md`, and opens the draft PR to `main`. The fix goes in through commits on that branch.
- **Bring main into develop**: appears after a release or a hotfix is merged and opens the `main` → `develop` PR with your login, so that the required checks run. Merge it with a merge commit, not squash.

## Why deploy through a request

The request says, in a single file, what runs in the cluster: version, replicas, variables and the resources the service uses. The history of the file is the history of what changed live, with each change reviewed in a PR. The Kubernetes manifests belong to the platform, so a fix in them reaches every service without a PR in each repository.

## Roll back a version

In the **Delivery › CI/CD pipeline** tab, choose the previous version, or revert in kratix-pedidos the PR that deployed the current version. After the merge, the previous version is back in about 3 minutes. The pipeline keeps the 10 newest images and the live one in ghcr.io.

## Change the service infrastructure

Everything is in the request, `pedidos/pedidos/servico-cotacao-frete.yaml`, and changes by PR in kratix-pedidos:

| What               | Field       | In the portal                            |
| ------------------ | ----------- | ---------------------------------------- |
| Replicas           | `replicas`  | Operations › Kubernetes, Change replicas |
| Variables          | `variaveis` | Operations › Configuration               |
| Database           | `usa`       | Operations › Resources, Add resource     |
| Memory of replicas | `tamanho`   | Only by PR                               |
| Bucket             | `usa`       | Operations › Resources, Add resource     |

The `usa` list says which resources the service uses. Each one has already been requested through the portal, belongs to the same team and is listed by its name in the catalog:

```yaml
usa:
  - tipo: banco
    nome: cotacao-frete-pedidos
    acesso: leitura-e-escrita
  - tipo: bucket
    nome: vendas-anexos
    acesso: somente-leitura # ou leitura-e-escrita
```

The database adds `PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER` and `PGPASSWORD` to the service, one database per service. The bucket adds its AWS name in `BUCKET_<NOME>`, without the team (`BUCKET_ANEXOS`), with access through the service's role and no stored key. An alias in `como` changes the name of the variable.

`tamanho` is `pequeno` (32 Mi requested and a 128 Mi limit), `medio` (96 and 256 Mi) or `grande` (256 and 512 Mi).
