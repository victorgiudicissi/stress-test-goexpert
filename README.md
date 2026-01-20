# stress-test-goexpert

Ferramenta CLI simples para executar testes de carga contra um serviço HTTP.

## Requisitos

- Go 1.25.6
- Docker (opcional, para executar via imagem)

## Build

Build usando make:

```
    make build
```

O binário será gerado em `bin/stress-cli`.

## Executar (binário)

Exemplo de execução local com o binário compilado:

```
    ./bin/stress-cli --url=https://example.com --requests=1000 --concurrency=10
```
## Executar via Docker

Build da imagem Docker (usa o `Dockerfile` do projeto):

```
    make docker-build
```
Executar a imagem:

```
    docker run --rm stress-cli:latest --url=https://example.com --requests=1000 --concurrency=10
```
