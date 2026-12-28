# Operação

## Sinais

| Sinal                                                                   | Onde ver                                       |
| ----------------------------------------------------------------------- | ---------------------------------------------- |
| Pods, réplicas e eventos                                                | **Operação › Kubernetes** do serviço no portal |
| Logs (JSON, uma linha por requisição, menos nas sondas e em `/metrics`) | **Operação › Logs** do serviço no portal       |
| Sync e histórico de deploys                                             | **Entrega › Argo CD** do serviço no portal     |
| Métricas                                                                | `GET /metrics` (formato do Prometheus)         |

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

| Sintoma                               | Causa provável                    | O que fazer                                            |
| ------------------------------------- | --------------------------------- | ------------------------------------------------------ |
| `ImagePullBackOff`                    | A imagem no ghcr.io ficou privada | Torne o pacote público em _Package settings_ no GitHub |
| `ImagePullBackOff` logo após publicar | A imagem do commit ainda não saiu | Espere a esteira `Entrega` daquele commit terminar     |
| 503 no navegador                      | Nenhum pod pronto                 | Veja **Operação › Kubernetes** e os eventos do pod     |
| `OOMKilled`                           | Memória acima do limite           | Aumente o `tamanho` no pedido do serviço, por PR       |

## Desligamento gracioso

No `SIGTERM`, o serviço passa a responder 503 em `/readyz`, espera 5 s para o gateway tirar o pod do balanceamento e só então fecha as conexões. O `terminationGracePeriodSeconds` é de 30 s.
