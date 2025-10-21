# Telnet Client

Простой telnet-клиент на Go с поддержкой конкурентного двунаправленного обмена данными.

## Структура проекта

```azure
├── cmd
│   └── main.go
├── go.mod
├── go.sum
├── internal
│   ├── client
│   │   ├── client.go
│   │   └── client_test.go
│   └── connection
│       ├── connection.go
│       └── connection_test.go
├── Makefile
└── README.md
```


## Использование

Подключиться к серверу:

`go run cmd/main.go <host> <port>`

Пример:
`go run cmd/main.go example.com 80`
`go run cmd/main.go localhost 8080`

### Сборка
`make build`