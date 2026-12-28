# Runbook

O que fazer quando o portal avisa que o serviço tem um problema. Cada aviso em **Notificações** abre o trecho dele aqui. Se um passo não ajudou, corrija esta página no mesmo PR do postmortem.

## Está com problema

O aviso chega quando o Argo CD marca o serviço como `Degraded` por mais de 2 minutos: algum Pod não sobe ou não fica pronto.

1. Abra a **Visão geral** do serviço: ela diz o que falhou e se uma versão nova acabou de entrar.
2. Em **Operação › Kubernetes**, veja os Pods e os eventos. Os casos comuns estão em [Operação](operacao.md#diagnostico-rapido).
3. Se o problema começou com a versão nova, volte para a anterior por **Entrega › Esteira CI/CD** e investigue depois, com o serviço no ar.
4. Em **Operação › Logs**, procure o erro na subida do Pod.

Quando voltar ao normal, chega outro aviso. Se o problema afetou alguém, registre o incidente em **Operação › Incidentes**.

## Está com muitos erros

O aviso chega quando a última hora e os últimos 5 minutos gastam a meta de disponibilidade rápido demais (respostas 5xx ou pedidos sem Pod pronto).

1. Abra **Operação › Saúde**: veja desde quando os erros subiram e se a latência subiu junto.
2. Compare com **Entrega › Histórico**: uma versão nova ou uma mudança de configuração na mesma hora é a suspeita número um. Se for, volte a versão por **Entrega › Esteira CI/CD**.
3. Em **Operação › Logs**, filtre as respostas 5xx para achar a rota e o erro.
4. Se o serviço depende de um banco ou de outra API (aba **Dependências**), confira se o problema está nela.
5. Se faltam Pods prontos, veja **Operação › Kubernetes** e **Operação › CPU e memória**: memória no limite derruba o Pod (`OOMKilled`).

Quando os últimos 5 minutos voltam para dentro da meta, chega o aviso de volta. Registre o incidente em **Operação › Incidentes** se alguém sentiu.

## Contatos

- Time dono: o dono deste serviço no catálogo.
- Plataforma DevOps: para o cluster, o portal e as esteiras.
