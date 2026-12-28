# Operations

## Signals

| Signal                                                                 | Where to see it                                             |
| ---------------------------------------------------------------------- | ----------------------------------------------------------- |
| Pods, replicas and events                                              | The service's **Operations › Kubernetes** tab in the portal |
| Logs (JSON, one line per request, except on the probes and `/metrics`) | The service's **Operations › Logs** tab in the portal       |
| Sync and deploy history                                                | The service's **Delivery › Argo CD** tab in the portal      |
| Metrics                                                                | `GET /metrics` (Prometheus format)                          |

Exposed metrics:

- `http_requests_total{rota,codigo}`: requests served.
- `http_request_duration_seconds_sum` and `_count`: total time and count, for the average latency.
- `processo_iniciado_em_segundos`: time when the process started (restarts show up here).

## Quick diagnosis

```sh
kubectl -n app-cotacao-frete get deploy,pods,hpa,pdb
kubectl -n app-cotacao-frete logs deploy/cotacao-frete --tail=50
kubectl -n app-cotacao-frete describe pod -l app.kubernetes.io/name=cotacao-frete
```

| Symptom                                 | Likely cause                           | What to do                                                 |
| --------------------------------------- | -------------------------------------- | ---------------------------------------------------------- |
| `ImagePullBackOff`                      | The image in ghcr.io became private    | Make the package public in _Package settings_ on GitHub    |
| `ImagePullBackOff` right after a deploy | The image for the commit isn't out yet | Wait for that commit's `Entrega` pipeline to finish        |
| 503 in the browser                      | No pod is ready                        | See the **Operations › Kubernetes** tab and the pod events |
| `OOMKilled`                             | Memory above the limit                 | Increase `tamanho` in the service request, by PR           |

## Graceful shutdown

On `SIGTERM`, the service starts responding 503 on `/readyz`, waits 5 s for the gateway to take the pod out of load balancing, and only then closes the connections. `terminationGracePeriodSeconds` is 30 s.
