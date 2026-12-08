Актуально на 08.12.2026

# Запуск 

Запускать `server` можно следующими способами:
- Локально на машине;
- В отдельном контейнере;
- В составе compose как `service` из `docker-compose.yml`;

## Локальный запуск

Локальный запуск стоит по умолчанию. При парсинге флага CLI дефолтное значение - `local`. Для этого нужно править конфиг `config.local.yml` и переменную `localConfigPath` в файле `configure-application.go` под хост. Запускать из `P004/server` командой:
```bash
$ go run cmd/api/main.go -env=local # Значение local установлено по умолчанию btw
```

## Запуск в виде отдельного контейнера 

В виде отдельного контейнера приложение запускается в связке с `PostgreSQL` из `docker-compose.yml`. Конфиг `config.docker.yml` настроен под работу в контейнере, путь `dockerConfigPath` в `configure-application.go` тоже. Всё что нужно для запуска - собрать образ командой в корне `server`:
```bash
$ docker build -f Dockerfile.loc -t p004-server-app:version .
```

Нужно также создатть том для логов:
```bash
$ docker volume create --name p004-logs
```

Перед запуском нужно в корне `P004` поднять `docker-compose` с базой:
```bash
$ docker compose -f docker-compose.loc.yml up
```

После этого контейнер необходимо запустить контейнер командой:
```bash 
$ docker run --rm --mount type=volume,src=p004-logs,dst=/application/log --name p004-server-app -p 8443:8443 p004-server-app:version
```

### Актуальные образы

На момент 08.12.2026 актуальный/промежуточный образ для сборки в виде отдельного контейнера - `p004-server-app:0.5`.

## Запуск в составе compose

Для запуска серверной части в составе приложения через `docker-compose.yml` необходимо использовать образ, собираемый командой:
```bash
$ docker build -f Dockerfile.cmps -t p004-server-app:1.0 .
```

Так же должны быть созданы необходимые для `compose` тома: `p004-logs` и `p00r-postgres-data`.

Всё приложение поднимается командой:
```bash
$ docker compose up
```

## Вспомогательные команды для отладки

Можно посмотреть логи контейнера, зайдя в временный контейнер с примонтированным к нему томом логов приложения:
```bash
$ docker run --rm -it -v p004-logs:/volume alpine sh
```
И там выполнить команду:
```bash
$ cat volume/log.txt
```
