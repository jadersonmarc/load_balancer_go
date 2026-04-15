# Load Balancer Go

Um load balancer HTTP simples em Go com round-robin, retry entre backends e health check periódico.

## Estrutura

- `main.go`: bootstrap da aplicação e leitura de flags.
- `internal/balancer`: regras do balanceador, pool de backends, proxies e health checks.
- `internal/balancer/load_balancer_test.go`: testes de unidade dos comportamentos principais.

## Como rodar

```bash
go run . -backends=http://localhost:8081,http://localhost:8082 -port=3030
```

Depois disso, envie requisições para:

```bash
curl http://localhost:3030
```

## Flags

- `-backends`: lista de backends separada por vírgula.
- `-port`: porta do load balancer. Padrão `3030`.

## Funcionalidades

- distribuição round-robin entre backends saudáveis,
- retry rápido no proxy antes de marcar o backend como indisponível,
- failover para outro backend quando um servidor cai,
- health check periódico a cada 2 minutos.

## Testes

```bash
go test ./...
```
