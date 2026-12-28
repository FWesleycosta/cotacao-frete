# Cotação de frete

API de cotações de frete, vitrine do caminho dourado da plataforma

|                        |                                        |
| ---------------------- | -------------------------------------- |
| Endereço               | <https://cotacao-frete.apps.lab.local> |
| Linguagem              | Go                                     |
| Namespace              | `app-cotacao-frete`                    |
| Application do Argo CD | `app-cotacao-frete`                    |
| Imagem                 | `ghcr.io/fwesleycosta/cotacao-frete`   |
| Dono                   | `vendas`                               |

## O que já vem pronto

- **Código** com as rotas `/`, `/healthz`, `/readyz` e `/metrics`, log em JSON (uma linha por requisição, menos em `/healthz`, `/readyz` e `/metrics`) e desligamento gracioso no `SIGTERM`.
- **Testes** que rodam no estágio `teste` do Dockerfile: o mesmo comando na sua máquina e na CI.
- **Imagem** pequena, sem shell, rodando como usuário 65532 com o sistema de arquivos só leitura.
- **Kubernetes**: Deployment, Service, HTTPRoute com HTTPS, HPA (2 a 4 réplicas), PodDisruptionBudget e NetworkPolicy (só o gateway chega no serviço).
- **Git Flow**: `develop` e `main` protegidas, com o lint, os testes e o título no padrão obrigatórios em todo pull request.
- **GitOps**: o pedido do serviço no kratix-pedidos diz o que está no ar, e cada versão é um PR nele. O Kratix gera os manifests e o Argo CD os aplica, então este repositório só tem o código.
- **Catálogo**: **Operação › Kubernetes**, **Operação › Logs** e **Entrega › Argo CD** já ligadas a este serviço.
