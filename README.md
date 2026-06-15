# Задание: Разработка тестируемого приложения

## Задание

Вам необходимо разработать HTTP-сервис, который принимает длинные URL и возвращает короткие идентификаторы, а также выполняет обратное преобразование.

## Требования

* Golang 1.22+

## Запуск кода

1. Склонировать репозиторий

```bash
git clone https://github.com/payfoxxx/Netology-Testing-Service.git
```

2. Запустить проект

```bash
go run .
```

3. Запустить тесты

```bash
go test -v
```

4. Покрытие кода тестами

```bash
go test -cover
```

5. Генерация HTML отчета покрытия тестами

```bash
go test -coverprofile=coverage.out && go tool cover -html=coverage.out
```
