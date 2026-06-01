# banco

sistema simples de banco por terminal, feito em go.

## o que ele faz
- criar conta (agora com senha de no min 6 numeros e sem senhas fracas)
- login com bloqueio progressivo (erra 3 vezes e toma block de 10s, dps 30s, 2min, 10min)
- digitar senha sem ninguem ver (fica tudo `***`)
- depositar e sacar dinheiro (verde pro deposito e vermelho pro saque)
- consultar saldo e extrato (com filtro pros ultimos 7 dias)
- suporte a varias contas
- desloga sozinho depois de 2 minutos se vc nao fizer nada
- salva tudo em um arquivo `accounts.enc` criptografado (aes-256) pra ninguem xeretar

## como rodar
só precisa ter o go instalado. na pasta raiz, roda:

```bash
go run src/main.go
```

## onde fica cada coisa
- `src/models`: estrutura das contas e transacoes
- `src/services`: regras de saque e deposito
- `src/db`: mexe com arquivo e criptografia
- `src/cli`: telas do terminal e inputs

