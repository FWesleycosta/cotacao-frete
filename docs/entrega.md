# Como a entrega funciona

```text
pull request ───────────► CI: lint + testes + imagem + análise (sem publicar)
merge na develop/main ──► CI: lint + testes + análise ─► ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>

PR no kratix-pedidos ───► pedidos/pedidos/servico-cotacao-frete.yaml
(versao)                       │
                               ▼
                  Kratix (Promise servico) gera os manifests
                               │
                               ▼
                  Argo CD (app-cotacao-frete) ─► namespace app-cotacao-frete
```

1. **Pull request**: a esteira `Entrega` roda o lint e os testes (estágios `lint` e `teste` do Dockerfile) e monta a imagem, sem publicar. O lint confere o formato e os erros comuns do código; se falhar, o log do passo "Lint" diz o arquivo e o comando que corrige. Depois, o passo "Análise da imagem" (Trivy) procura falhas de segurança CRITICAL ou HIGH que já têm correção, no sistema da imagem e nas dependências; se achar, a tabela no log diz o pacote e a versão que corrige, e o caminho é atualizar a imagem base no Dockerfile ou a dependência. O job **Testes e imagem** e o check **titulo / Título no padrão**, que confere o título do PR, são obrigatórios para o merge na `develop` e na `main`.
2. **Merge na `develop` ou na `main`**: publica `ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>`. O resumo da execução mostra a versão para publicar.
3. **Publicação**: em **Entrega › Esteira CI/CD** do serviço, no portal, escolha a versão. O portal abre um PR no kratix-pedidos que troca a `versao` em `pedidos/pedidos/servico-cotacao-frete.yaml`.
4. **Kratix**: depois do merge, a Promise `servico` gera os manifests com essa versão.
5. **Argo CD**: a Application `app-cotacao-frete` aplica os manifests no cluster (sync automático, com `prune` e `selfHeal`).

## Preview de pull request

Coloque o rótulo **`preview`** em um pull request e, em 2 a 4 minutos, ele ganha um ambiente só dele:

```text
PR #12 com o rótulo preview ─► CI (Preview): testes ─► ghcr.io/fwesleycosta/cotacao-frete:pr-12-<sha>
                                         └──► manifests ─► branch ambiente/pr-12
                                                              │
                     ApplicationSet previews ─► app-cotacao-frete-pr-12 ◄┘
                                                              │
                                https://cotacao-frete-pr-12.apps.lab.local
```

- A CI comenta o endereço no PR e atualiza o ambiente a cada commit.
- O preview usa os mesmos manifests da produção, com 1 réplica, sem HPA nem PDB e com as variáveis do pedido. Banco e bucket ficam de fora, porque as credenciais deles só existem no namespace do serviço.
- O serviço precisa já ter sido publicado uma vez, porque o preview sai do pedido dele.
- Fechar o PR, fazer o merge ou tirar o rótulo apaga tudo: a branch `ambiente/pr-<n>`, a Application e o namespace `app-cotacao-frete-pr-<n>`.
- PRs vindos de fork não ganham preview, porque não recebem permissão de escrita.
- Cabem 3 previews abertos ao mesmo tempo por serviço, para não apertar o cluster. Os PRs mais antigos têm a vaga: o 4º perde o rótulo e recebe um comentário, e basta tirar o rótulo de outro PR e pôr de novo neste.
- Cada preview tem uma cota: até 4 pods, 500m de CPU e 256 Mi de memória pedidos e 512 Mi de limite. Contêiner sem `resources` ganha 10m de CPU e 32 Mi pedidos e 128 Mi de limite.

## Versões

Quando um pull request de `release/vX.Y.Z` ou `hotfix/vX.Y.Z` é mesclado na `main`, a esteira `Release` cria a tag anotada `vX.Y.Z` no merge commit e a GitHub Release. As notas são o trecho `## [X.Y.Z]` do `CHANGELOG.md`; sem esse trecho, o GitHub gera as notas pelos pull requests. Se a tag ou a Release já existirem, a esteira não faz nada.

A release e o hotfix se abrem pelo portal, em **Entrega › Esteira CI/CD** do serviço:

- **Abrir a release**: cria `release/vX.Y.Z` a partir da `develop`, com o rascunho do `CHANGELOG.md` montado pelos títulos das mudanças, e abre o PR em rascunho para a `main`.
- **Abrir um hotfix**: cria `hotfix/vX.Y.Z` a partir da `main`, com a versão de correção seguinte e o que ela corrige no `CHANGELOG.md`, e abre o PR em rascunho para a `main`. A correção entra por commits nessa branch.
- **Trazer a main para a develop**: aparece depois do merge de uma release ou de um hotfix e abre o PR `main` → `develop` com o seu login, para os checks obrigatórios rodarem. Mescle com merge commit, não squash.

## Por que publicar por um pedido

O pedido diz, num arquivo só, o que roda no cluster: versão, réplicas, variáveis e os recursos que o serviço usa. O histórico do arquivo é o histórico do que mudou no ar, com cada mudança revisada num PR. Os manifests do Kubernetes são da plataforma, então uma correção neles chega a todos os serviços sem PR em cada repositório.

## Voltar uma versão

Em **Entrega › Esteira CI/CD**, escolha a versão anterior, ou reverta no kratix-pedidos o PR que publicou a versão atual. Depois do merge, a versão anterior volta em cerca de 3 minutos. A esteira guarda no ghcr.io as 10 imagens mais novas e a que está no ar.

## Mudar a infraestrutura do serviço

Tudo está no pedido, `pedidos/pedidos/servico-cotacao-frete.yaml`, e muda por PR no kratix-pedidos:

| O que                | Campo       | Pelo portal                            |
| -------------------- | ----------- | -------------------------------------- |
| Réplicas             | `replicas`  | Operação › Kubernetes, Mudar réplicas  |
| Variáveis            | `variaveis` | Operação › Configuração                |
| Banco                | `usa`       | Operação › Recursos, Adicionar recurso |
| Memória das réplicas | `tamanho`   | Só pelo PR                             |
| Bucket               | `usa`       | Operação › Recursos, Adicionar recurso |

A lista `usa` diz quais recursos o serviço usa. Cada um já foi pedido pelo portal, é do mesmo time e entra pelo nome dele no catálogo:

```yaml
usa:
  - tipo: banco
    nome: cotacao-frete-pedidos
    acesso: leitura-e-escrita
  - tipo: bucket
    nome: vendas-anexos
    acesso: somente-leitura # ou leitura-e-escrita
```

O banco põe `PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER` e `PGPASSWORD` no serviço, um banco por serviço. O bucket põe o nome dele na AWS em `BUCKET_<NOME>`, sem o time (`BUCKET_ANEXOS`), com o acesso pela role do serviço, sem chave guardada. Um apelido em `como` troca o nome da variável.

O `tamanho` é `pequeno` (32 Mi pedidos e 128 Mi de limite), `medio` (96 e 256 Mi) ou `grande` (256 e 512 Mi).
