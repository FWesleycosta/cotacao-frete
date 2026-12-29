# Changelog

## [Unreleased]

## [0.2.9] - 2026-12-28

### Alterado

- No catálogo, a anotação que aponta o pedido do serviço no kratix-pedidos passa a ser `trilha.io/publicacao`, no lugar de `lab.local/publicacao`.

### Corrigido

- A documentação usa o nome "Cotação de frete" e o caminho atual das abas do portal, e o link de edição abre a `develop`.

## [0.2.8] - 2026-12-24

### Adicionado

- Documentação do serviço em inglês, mostrada pelo portal conforme o idioma escolhido.

### Alterado

- A página de entrega usa os nomes novos do acesso aos recursos: `somente-leitura` e `leitura-e-escrita`.

### Corrigido

- A documentação diz que `/healthz`, `/readyz` e `/metrics` não geram linha de log e que a imagem não tem shell.

## [0.2.7] - 2026-12-14

### Alterado

- O serviço passa a ser publicado por um pedido ao Kratix: versão, réplicas e variáveis ficam em `pedidos/pedidos/servico-cotacao-frete.yaml`, no kratix-pedidos, e as ações do portal abrem PR nesse arquivo. Os manifests do Kubernetes passam a ser da plataforma, e a pasta `deploy/` sai deste repositório.
- A limpeza de imagens antigas nunca apaga a versão que está no ar.

### Adicionado

- Runbook dos avisos e pasta de incidentes na documentação do serviço.

## [0.2.6] - 2026-12-12

### Alterado

- O catálogo declara que o serviço usa a API `clientes` do Cadastro, e a ligação aparece na aba Dependências do portal.

## [0.2.5] - 2026-12-12

### Alterado

- As esteiras Entrega, Release e Preview passam a chamar a lógica do Reusable-Actions pela `@main`: uma correção lá chega a este serviço sem PR. O check obrigatório continua se chamando "Testes e imagem".
- A esteira Entrega passa a analisar a imagem com o Trivy antes de publicar e barra o merge quando há falha CRITICAL ou HIGH com correção.

### Adicionado

- Esteira Imagem no ar: toda segunda analisa a imagem que está no ar e manda o resultado ao code scanning, categoria `imagem-no-ar`.
- Esteira Modelo em dia: toda segunda compara os workflows, o template de PR e o `dependabot.yml` com o modelo criar-servico e abre uma issue quando há diferença.

## [0.2.4] - 2026-12-11

### Adicionado

- O Dependabot abre toda segunda um pull request por grupo para a `develop`, com as atualizações das bibliotecas Go, da imagem base do Dockerfile (sem troca de versão maior) e das actions dos workflows.

## [0.2.3] - 2026-12-11

### Corrigido

- Teste da I16: hotfix aberto pelo portal, não mesclar

## [0.2.2] - 2026-12-10
### Alterado
- A esteira passa a rodar o lint (gofmt e go vet, no estágio `lint` do Dockerfile) antes dos testes, dentro do check "Testes e imagem".
- Os pull requests para a `develop` e a `main` passam a exigir o check "titulo / Título no padrão", que confere o título contra o Conventional Commits.

### Corrigido
- O catálogo passa a dizer onde está a versão no ar (`lab.local/publicacao`), para o portal mostrar "No ar" e o botão de voltar versão na aba Esteira CI/CD.

## [0.2.1] - 2026-12-10
### Alterado
- No catálogo do portal, o serviço passa a ter o Time de Vendas como dono, no lugar da Plataforma DevOps.

## [0.2.0] - 2026-12-10
### Alterado
- A versão no ar passa a ser escolhida no homelab-gitops: um PR troca o commit e a imagem em `servicos/cotacao-frete/kustomization.yaml`, e voltar uma versão é reverter esse PR. A esteira só testa e publica a imagem, agora também a cada merge na `develop`, e guarda as 10 imagens mais novas.
- Os pull requests para a `develop` e a `main` só podem ser mesclados com o job "Testes e imagem" verde.

## [0.1.5] - 2026-12-09
### Corrigido
- As raspagens do Prometheus no `/metrics` deixam de gerar uma linha de log cada uma, e a aba Logs do portal mostra só as requisições de verdade.

## [0.1.4] - 2026-12-09
### Alterado
- Os pull requests passam a rodar a checagem do catálogo, que confere o `catalog-info.yaml` antes do merge.

## [0.1.3] - 2026-12-07
### Alterado
- No catálogo do portal, o serviço passa a ter o time `plataforma` como dono, o título "Cotação de frete" e uma descrição que diz o que ele é: o serviço de exemplo criado pelo portal.

## [0.1.2] - 2026-12-05
### Corrigido
- Os arquivos voltam a usar fim de linha LF, e o `.gitattributes` passa a fixar esse padrão para que ele não mude de novo.

## [0.1.1] - 2026-12-05
### Corrigido
- A esteira de entrega restaura a cópia de trabalho antes de gravar a branch `ambiente/lab`, para que a publicação no ambiente de laboratório não falhe.
