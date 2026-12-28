# Cotação de frete

Freight quote API, showcase of the platform's golden path

|                     |                                        |
| ------------------- | -------------------------------------- |
| Address             | <https://cotacao-frete.apps.lab.local> |
| Language            | Go                                     |
| Namespace           | `app-cotacao-frete`                    |
| Argo CD Application | `app-cotacao-frete`                    |
| Image               | `ghcr.io/fwesleycosta/cotacao-frete`   |
| Owner               | `vendas`                               |

## What comes ready

- **Code** with the routes `/`, `/healthz`, `/readyz` and `/metrics`, JSON logs (one line per request, except on `/healthz`, `/readyz` and `/metrics`) and graceful shutdown on `SIGTERM`.
- **Tests** that run in the `teste` stage of the Dockerfile: the same command on your machine and in CI.
- **Image** that is small, has no shell, and runs as user 65532 with a read-only file system.
- **Kubernetes**: Deployment, Service, HTTPRoute with HTTPS, HPA (2 to 4 replicas), PodDisruptionBudget and NetworkPolicy (only the gateway reaches the service).
- **Git Flow**: `develop` and `main` are protected, with lint, tests and a title that follows the standard required on every pull request.
- **GitOps**: the service request in kratix-pedidos says what is live, and each version is a PR there. Kratix generates the manifests and Argo CD applies them, so this repository only has the code.
- **Catalog**: **Operations › Kubernetes**, **Operations › Logs** and **Delivery › Argo CD** already connected to this service.
