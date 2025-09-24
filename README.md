# ToDo API на Go
Микросервис для создания, обновления, удаления, вывода задач с использованием Go, PostgreSQL, Docker, JWT
## Возможности
- Регистрация и аутентификация пользователя
- CRUD задач
- Данные хранятся в Postgre
- Хранится в Docker
## Запуск через Docker
```bash
docker-compose up --buld -d # Создание и запуск контейнера в фоне
docker-compose ps # Список запущенных контейнеров
docker-compose logs todo_api # Логи контейнера
docker-compose down # Остановка и удаление контейнеров
```
API доступно на http://localhost:8080

## Миграции базы
Создание таблиц расположенных в /migrations происходит автоматически при запуске контейнера, если БД пустая

## Регистрация
```curl -X POST http://localhost:8080/register -H "Content-Type: application/json" -d "{\"username\":\"<name>\",\"password\":\"<password>\"}"  ```

## Аутентификация
```curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d "{\"username\":\"<name>\",\"password\":\"<password>\"}" ```

## Создать задачу
```curl -X POST http://localhost:8080/task -H "Authorization: Bearer <token>" -H "Content-Type: application/json" -d "{\"title\":\"<title>\"}" ```

## Обновить задачу
```curl -X PUT http://localhost:8080/task/<id> -H "Authorization: Bearer <token>" -H "Content-Type: application/json" -d "{\"title\":\"<title>\",\"done\":false}" ```
## Удалить задачу
```curl -X DELETE http://localhost:8080/task/<id> -H "Authorization: Bearer <token>"```
## Вывести список задач
```curl http://localhost:8080/task -H "Authorization: Bearer <token>" ```