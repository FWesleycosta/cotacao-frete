# Changelog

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
