# promrtk-service-server
PromRTK Service Server

PromRTK Service Server — REST API сервис на языке Go для учёта и управления парком промышленных роботов. Обеспечивает безопасную регистрацию и авторизацию пользователей через JWT-токены, выполнение CRUD-операций над записями роботов и хранение данных в PostgreSQL.


Возможности

Аутентификация и авторизация
- Регистрация новых пользователей с хешированием паролей (bcrypt)
- Авторизация по логину и паролю с выдачей JWT-токена
- Валидация JWT-токенов при каждом запросе к защищённым ресурсам
- Разграничение доступа: пользователь работает только со своими записями

Управление роботами
- Создание записей роботов (модель, серийный номер, год, операция, доп. оси)
- Получение списка всех роботов текущего пользователя
- Получение детальной информации о роботе по ID
- Частичное обновление записей роботов (PATCH)
- Удаление записей роботов

Системные функции
- Логгирование всех HTTP-запросов (метод, путь, время выполнения)
- Health-check endpoints для мониторинга работоспособности
- Загрузка конфигурации из .env файла
- Маршрутизация запросов через chi router


Технологии

- Go 1.21+ — основной язык программирования
- PostgreSQL 13+ — реляционная база данных
- chi/v5 — HTTP роутер
- golang-jwt/jwt/v5 — работа с JWT-токенами
- bcrypt — хеширование паролей
- godotenv — загрузка переменных окружения
- Docker — контейнеризация (опционально)


Установка

Требования:
- Go 1.21 или выше
- PostgreSQL 13 или выше
- Windows 10/11, Linux или macOS
- 512 МБ ОЗУ

Клонирование репозитория:

git clone https://github.com/твой_логин/promrtk-service-server.git
cd promrtk-service-server

Создание базы данных:

CREATE DATABASE promrtk;
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL
);

CREATE TABLE robots (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    model VARCHAR(100) NOT NULL,
    serial_number VARCHAR(100) UNIQUE NOT NULL,
    year INTEGER,
    operation_name VARCHAR(255),
    additional_axes BOOLEAN DEFAULT FALSE
);

Сборка и запуск:

go mod download

go build -o service_bin ./cmd/service/main.go

./service_bin

или

go run cmd/service/main.go


Конфигурация

.env файл:

PORT=8080
HOST=localhost
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=promrtk
DB_SSLMODE=disable
JWT_SECRET=your-secret-key-change-this

Все переменные окружения обязательны. При отсутствии любой переменной сервер не запустится.


API Endpoints

Публичные:
- POST /register — регистрация пользователя
- POST /login — авторизация и получение токена
- GET /health — проверка работоспособности

Защищённые (требуют Authorization: Bearer <token>):
- GET /robots — список всех роботов
- GET /robots/{id} — робот по ID
- POST /robots — создать робота
- PATCH /robots/{id} — обновить робота
- DELETE /robots/{id} — удалить робота


Производительность

- Время ответа API: не более 200 мс
- Поддержка одновременных подключений: 100+
- Время запуска сервера: не более 2 секунд
- Пул соединений с БД для эффективной работы


Устранение неполадок

Ошибка подключения к БД:
- Проверьте, что PostgreSQL запущен
- Убедитесь, что параметры в .env корректны
- Проверьте доступность порта 5432

Порт 8080 уже занят:
- Найдите процесс: netstat -ano | findstr :8080
- Завершите процесс или измените PORT в .env

Ошибка "Токен отсутствует":
- Убедитесь, что передаёте заголовок Authorization: Bearer <token>
- Проверьте, что токен получен через POST /login

Ошибка "error data format":
- Проверьте формат JSON в теле запроса
- Убедитесь, что все обязательные поля заполнены

Сервер не запускается:
- Проверьте версию Go: go version
- Требуется Go 1.21 или выше
- Убедитесь, что файл .env существует и содержит все переменные
