# Como entrega

```text
pull request ───────────► CI: testes + imagem (sem publicar)
merge na develop/main ──► CI: testes ─► ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>

PR no homelab-gitops ───► servicos/cotacao-frete/kustomization.yaml
(commit + tag)                 │
                               ▼
                  Argo CD (app-cotacao-frete) ─► namespace app-cotacao-frete
```

1. **Pull request**: a esteira `Entrega` roda o lint e os testes (estágios `lint` e `teste` do Dockerfile) e monta a imagem, sem publicar. O job **Testes e imagem** e o check **titulo / Título no padrão**, que confere o título do PR, são obrigatórios para o merge na `develop` e na `main`.
2. **Merge na `develop` ou na `main`**: publica `ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>`. O resumo da execução mostra o commit e a tag para publicar.
3. **Publicação**: um PR no homelab-gitops troca, em `servicos/cotacao-frete/kustomization.yaml`, o `ref=` (commit de `deploy/`) e o `newTag:` (imagem do mesmo commit).
4. **Argo CD**: a Application `app-cotacao-frete` lê essa pasta e aplica no cluster (sync automático, com `prune` e `selfHeal`).

## Por que publicar pelo homelab-gitops

O `kustomization.yaml` do homelab-gitops diz exatamente qual commit de `deploy/` e qual imagem rodam no cluster. O histórico do arquivo é o histórico de publicações, cada uma revisada num PR, do mesmo jeito que os outros serviços do portal.

## Voltar uma versão

Reverta, no homelab-gitops, o PR que publicou a versão atual (ou abra um PR com o `ref=` e o `newTag:` anteriores). Depois do merge, o Argo CD aplica a versão anterior no próximo ciclo (até 3 minutos, ou na hora com **Refresh**). A esteira guarda no ghcr.io as 10 imagens mais novas e a que está no ar.

## Mudar a infraestrutura do serviço

Tudo está em `deploy/`: réplicas no `hpa.yaml`, memória no `deployment.yaml`, rota no `httproute.yaml`. Mude num pull request; a mudança chega ao cluster quando um PR no homelab-gitops publicar um commit que a contém.
