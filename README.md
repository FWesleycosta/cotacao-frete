# Cotacao Frete

API de cotações de frete, vitrine do caminho dourado da plataforma

No ar em **https://cotacao-frete.apps.lab.local** · Go · criado pelo portal ([template Serviço do zero ao ar](https://backstage.lab.local/create/templates/default/servico-zero-ao-ar)).

| Rota           | Para quê                                                            |
| -------------- | ------------------------------------------------------------------- |
| `GET /`        | Resposta de exemplo, com a versão que está no ar                    |
| `GET /healthz` | Liveness: o processo está vivo                                      |
| `GET /readyz`  | Readiness: pronto para receber tráfego (503 durante o desligamento) |
| `GET /metrics` | Métricas no formato do Prometheus                                   |

## Rodar na sua máquina

```sh
go test ./... && go run .
```

Com Docker, o mesmo ambiente da CI:

```sh
docker build --target lint .    # gofmt e go vet
docker build --target teste .   # testes
docker build -t cotacao-frete . && docker run --rm -p 8080:8080 cotacao-frete
```

## Como uma mudança chega ao ar

1. Pull request para a `develop` (a CI testa e monta a imagem).
2. Merge na `develop` ou na `main`: a CI publica `ghcr.io/fwesleycosta/cotacao-frete:sha-<commit>`. O merge de uma `release/vX.Y.Z` ou de um `hotfix/vX.Y.Z` na `main` também cria a tag `vX.Y.Z` e a GitHub Release.
3. Publicação: na aba Esteira CI/CD do serviço, no portal, escolha a versão. O portal abre um PR que troca a `versao` em `pedidos/pedidos/servico-cotacao-frete.yaml`, no kratix-pedidos. Depois do merge, o Kratix gera os manifests e o Argo CD os aplica no namespace `app-cotacao-frete`.

Detalhes, rollback e operação na documentação (TechDocs) no portal.
