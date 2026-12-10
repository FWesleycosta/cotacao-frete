# Cotacao Frete

API de cotações de frete, vitrine do caminho dourado da plataforma

|                        |                                |
| ---------------------- | ------------------------------ |
| Endereço               | <https://cotacao-frete.apps.lab.local>   |
| Linguagem              | Go    |
| Namespace              | `app-cotacao-frete`       |
| Application do Argo CD | `app-cotacao-frete`       |
| Imagem                 | `ghcr.io/fwesleycosta/cotacao-frete` |
| Dono                   | `plataforma`            |

## O que já vem pronto

- **Código** com as rotas `/`, `/healthz`, `/readyz` e `/metrics`, log em JSON (uma linha por requisição) e desligamento gracioso no `SIGTERM`.
- **Testes** que rodam no estágio `teste` do Dockerfile: o mesmo comando na sua máquina e na CI.
- **Imagem** pequena, sem shell de root, rodando como usuário 65532 com o sistema de arquivos só leitura.
- **Kubernetes**: Deployment, Service, HTTPRoute com HTTPS, HPA (2 a 4 réplicas), PodDisruptionBudget e NetworkPolicy (só o gateway chega no serviço).
- **Git Flow**: `develop` e `main` protegidas, com o lint, os testes e o título no padrão obrigatórios em todo pull request.
- **GitOps**: cada versão no ar é um PR no homelab-gitops, aplicado pelo Argo CD.
- **Catálogo**: abas Kubernetes, Logs e Argo CD já ligadas a este serviço.
