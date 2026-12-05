# Como entrega

```text
pull request ──► CI: testes + imagem (sem publicar)
merge na main ─► CI: testes ─► ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>
                          └──► manifests renderizados ─► branch ambiente/lab
                                                           │
                                     Argo CD (app-cotacao-frete) ◄┘
                                           │
                                           ▼
                              namespace app-cotacao-frete
```

1. **Pull request**: a esteira `Entrega` roda os testes (estágio `teste` do Dockerfile) e monta a imagem, sem publicar.
2. **Push na `main`**: publica `ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>`, troca a imagem em `deploy/kustomization.yaml`, roda `kubectl kustomize deploy` e grava o resultado como `manifests.yaml` no branch `ambiente/lab`.
3. **Argo CD**: a Application `app-cotacao-frete` lê esse branch e aplica no cluster (sync automático, com `prune` e `selfHeal`).

## Por que um branch de ambiente

O que está em `ambiente/lab` é exatamente o que roda no cluster, já renderizado. O histórico do branch é o histórico de deploys, e o diff de cada commit mostra o que mudou de verdade (imagem, réplicas, rota), sem precisar rodar o kustomize de cabeça.

## Voltar uma versão

```sh
git fetch origin ambiente/lab
git switch ambiente/lab
git revert --no-edit HEAD
git push origin ambiente/lab
```

O Argo CD aplica a versão anterior no próximo ciclo (até 3 minutos, ou na hora com **Refresh**). O próximo merge na `main` volta a gravar o branch.

## Mudar a infraestrutura do serviço

Tudo está em `deploy/`: réplicas no `hpa.yaml`, memória no `deployment.yaml`, rota no `httproute.yaml`. Mude num pull request; o merge na `main` leva ao cluster.
