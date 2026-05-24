
# Distributed mygrep

`mygrep` — распределённая CLI-утилита, упрощённый аналог `grep`.

Программа работает в двух режимах:

- `worker` — сервер, который обрабатывает часть данных;
- `coordinator` — клиент, который читает файл, делит его на части, отправляет задания worker-серверам и собирает результат.

## Поддерживаемые флаги

Флаги grep-режима:

| Флаг | Описание |
|---|---|
| `-A N` | вывести N строк после найденной строки |
| `-B N` | вывести N строк до найденной строки |
| `-C N` | вывести N строк контекста вокруг найденной строки |
| `-c` | вывести только количество совпадений |
| `-i` | игнорировать регистр |
| `-v` | вывести строки, не совпадающие с шаблоном |
| `-F` | искать фиксированную строку, а не regexp |
| `-n` | выводить номер строки |

Флаги распределённого режима:

| Флаг | Описание |
|---|---|
| `--serve` | запустить worker-сервер |
| `--addr` | адрес worker-сервера |
| `--peers` | список worker-серверов через запятую |

## Структура

```text
.
├── cmd/mygrep/main.go
├── internal
│   ├── coordinator
│   ├── grep
│   ├── protocol
│   └── worker
├── test
│   ├── test.sh
│   └── testdata.txt
├── go.mod
├── makefile
└── README.md
````

## Сборка

```bash
make build
```

После сборки бинарник будет находиться здесь:

```text
bin/mygrep
```

## Запуск worker-серверов

В разных терминалах:

```bash
./bin/mygrep --serve --addr :9001
```

```bash
./bin/mygrep --serve --addr :9002
```

```bash
./bin/mygrep --serve --addr :9003
```

Или через Makefile:

```bash
make run-worker1
make run-worker2
make run-worker3
```

## Запуск coordinator

```bash
./bin/mygrep --peers localhost:9001,localhost:9002,localhost:9003 -i -n "error" ./test/testdata.txt
```

Можно использовать короткую запись:

```bash
./bin/mygrep --peers :9001,:9002,:9003 -i -n "error" ./test/testdata.txt
```

## Как это работает

Coordinator:

1. читает входной файл;
2. делит его на части;
3. отправляет части worker-серверам;
4. получает ответы через channel;
5. проверяет кворум;
6. объединяет и печатает результат.

Worker:

1. принимает HTTP-запрос;
2. применяет grep-логику к полученному фрагменту;
3. возвращает найденные строки coordinator-процессу.

Кворум считается так:

```text
N / 2 + 1
```

Например, для трёх worker-серверов кворум равен двум.

## Примеры

Поиск без учёта регистра:

```bash
./bin/mygrep --peers :9001,:9002,:9003 -i "error" ./test/testdata.txt
```

Поиск с номерами строк:

```bash
./bin/mygrep --peers :9001,:9002,:9003 -n "error" ./test/testdata.txt
```

Подсчёт совпадений:

```bash
./bin/mygrep --peers :9001,:9002,:9003 -c "error" ./test/testdata.txt
```

Поиск фиксированной строки:

```bash
./bin/mygrep --peers :9001,:9002,:9003 -F "a.c" ./test/testdata.txt
```

## Сравнение с grep

```bash
grep -i -n "error" ./test/testdata.txt > expected.txt

./bin/mygrep --peers :9001,:9002,:9003 -i -n "error" ./test/testdata.txt > actual.txt

diff -u expected.txt actual.txt
```

Если `diff` ничего не вывел, результаты совпадают.

## Тесты

```bash
make test
```

Полная проверка проекта:

```bash
make all
```

Она запускает форматирование, `go vet`, `golint`, тесты и сборку.

```

