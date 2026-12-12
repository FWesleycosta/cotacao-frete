## O que muda

<!-- Resumo objetivo da mudança. -->

## Por que

<!-- O problema que isto resolve e para quem. -->

## Como testar

<!-- Passos para conferir o resultado. -->

## Riscos e rollback

<!-- O que pode dar errado e como voltar atrás. -->

## Checklist

- [ ] A branch (`feature/`, `fix/` ou `chore/`) saiu da `develop` e este pull request aponta para a `develop`
- [ ] O título segue o Conventional Commits (por exemplo, `feat: adiciona o filtro`), porque vira a mensagem do squash (pull request de `feature/`, `fix/` ou `chore/`)
- [ ] Se for release: o pull request é de `release/vX.Y.Z` para a `main`, com merge commit, e a `develop` é sincronizada depois
- [ ] Lint e testes passam na sua máquina (`docker build --target lint .` e `docker build --target teste .`)
- [ ] README e `docs/` atualizados, se a mudança pedir
- [ ] Sem segredos no diff
