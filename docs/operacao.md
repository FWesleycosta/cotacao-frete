# Operação

## Sinais

| Sinal                                 | Onde ver                                |
| ------------------------------------- | --------------------------------------- |
| Pods, réplicas e eventos              | Aba **Kubernetes** do serviço no portal |
| Logs (JSON, uma linha por requisição) | Aba **Logs** do serviço no portal       |
| Sync e histórico de deploys           | Aba **Argo CD** do serviço no portal    |
| Métricas                              | `GET /metrics` (formato do Prometheus)  |

Métricas expostas:

- `http_requests_total{rota,codigo}`: requisições atendidas.
- `http_request_duration_seconds_sum` e `_count`: tempo total e quantidade, para a latência média.
- `processo_iniciado_em_segundos`: hora em que o processo subiu (reinícios aparecem aqui).

## Diagnóstico rápido

```sh
kubectl -n app-cotacao-frete get deploy,pods,hpa,pdb
kubectl -n app-cotacao-frete logs deploy/cotacao-frete --tail=50
kubectl -n app-cotacao-frete describe pod -l app.kubernetes.io/name=cotacao-frete
```

| Sintoma                                   | Causa provável                           | O que fazer                                               |
| ----------------------------------------- | ---------------------------------------- | --------------------------------------------------------- |
| `ImagePullBackOff`                        | A imagem no ghcr.io ficou privada        | Torne o pacote público em _Package settings_ no GitHub    |
| Application `Missing` / `ComparisonError` | O branch `ambiente/lab` ainda não existe | Espere a primeira execução da esteira `Entrega` na `main` |
| 503 no navegador                          | Nenhum pod pronto                        | Veja a aba Kubernetes e os eventos do pod                 |
| `OOMKilled`                               | Memória acima do limite                  | Aumente `limits.memory` em `deploy/deployment.yaml`       |

## Desligamento gracioso

No `SIGTERM`, o serviço passa a responder 503 em `/readyz`, espera 5 s para o gateway tirar o pod do balanceamento e só então fecha as conexões. O `terminationGracePeriodSeconds` é de 30 s.
