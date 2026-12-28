# Hotel Booking API

Сервис поиска и бронирования номеров в сети отелей.

## Технологии

- Go
- PostgreSQL
- REST API
- pgx
- golang-migrate

## Функциональные требования

## Нефункциональные требования

## Основные сущности системы

## ER-диаграмма

![ER-диаграмма](images/er-diagram.png)

## Нормализация базы данных

## REST API

Базовый путь — `/api/v1`.

Формат данных — `JSON`.

### Health

#### GET /health

Проверяет доступность HTTP-сервера и PostgreSQL.

**Response — 200 OK**

```json
{
    "status": "ok",
    "database": "connected"
}
```

**Response — 503 Service Unavailable**

```json
{
    "status": "error",
    "database": "unavailable"
}
```

### Hotels

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /hotels | Создать отель |
| GET | /hotels/{id} | Получить отель |
| PATCH | /hotels/{id} | Изменить отель |
| DELETE | /hotels/{id} | Удалить отель |

#### POST /hotels

Создаёт новый отель.

**Request body**

```json
{
    "name": "Grand Hotel",
    "city": "Ekaterinburg",
    "address": "Lenina 10",
    "description": "Hotel in the city center",
    "rating": 4.5
}
```

**Response — 201 Created**

```json
{
    "id": 1,
    "name": "Grand Hotel",
    "city": "Ekaterinburg",
    "address": "Lenina 10",
    "description": "Hotel in the city center",
    "rating": 4.5
}
```

#### GET /hotels

Возвращает список всех отелей.

**Response — 200 OK**

```json
[
    {
        "id": 1,
        "name": "Grand Hotel",
        "city": "Ekaterinburg",
        "address": "Lenina 10",
        "description": "Hotel in the city center",
        "rating": 4.5
    }
]
```

#### GET /hotels/{id}

Возвращает отель по идентификатору.

**Response — 200 OK**

```json
{
    "id": 1,
    "name": "Grand Hotel",
    "city": "Ekaterinburg",
    "address": "Lenina 10",
    "description": "Hotel in the city center",
    "rating": 4.5
}
```

#### PATCH /hotels/{id}

Частично изменяет данные отеля.

Пользователь передаёт только изменяемые поля.

**Request body**

```json
{
    "rating": 4.8
}
```

**Response — 200 OK**

```json
{
    "id": 1,
    "name": "Grand Hotel",
    "city": "Ekaterinburg",
    "address": "Lenina 10",
    "description": "Hotel in the city center",
    "rating": 4.8
}
```

#### DELETE /hotels/{id}

Удаляет отель по идентификатору.

**Response — 204 No Content**

Тело ответа отсутствует.

### Room Types

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /room-types | Создать тип номера |
| GET | /room-types | Получить все типы номеров |
| GET | /room-types/{id} | Получить тип номера |
| PATCH | /room-types/{id} | Изменить тип номера |
| DELETE | /room-types/{id} | Удалить тип номера |

#### POST /room-types

**Request body**

```json
{
    "hotel_id": 1,
    "name": "Standard",
    "description": "Standard double room",
    "capacity": 2
}
```

**Response — 201 Created**

```json
{
    "id": 1,
    "hotel_id": 1,
    "name": "Standard",
    "description": "Standard double room",
    "capacity": 2
}
```

#### GET /room-types

Возвращает массив типов номеров.

**Response — 200 OK**

#### GET /room-types/{id}

Возвращает объект типа номера.

**Response — 200 OK**

#### PATCH /room-types/{id}

Изменяет указанные поля.

**Request body**

```json
{
    "capacity": 3
}
```

**Response — 200 OK**

Возвращает обновлённый объект типа номера.

#### DELETE /room-types/{id}

Удаляет тип номера.

**Response — 204 No Content**

### Rooms

Номер комнаты — непустая строка длиной до 20 символов. Значение уникально в пределах типа номера.

| Метод | Путь | Результат |
|---|---|---|
| POST | /rooms | 201, созданная запись |
| GET | /rooms | 200, массив записей |
| GET | /rooms/{id} | 200, одна запись |
| PATCH | /rooms/{id} | 200, обновлённая запись |
| DELETE | /rooms/{id} | 204, без тела |

Пример POST. Все поля обязательны. В ответе сервер добавляет поле `id`.

```json
{"room_type_id": 1, "number": "101"}
```

Пример PATCH. Передай хотя бы одно поле. Пропущенные поля сохраняют свои значения.

```json
{"number": "102"}
```

Ошибки — 400 при неверных данных, 404 при отсутствии записи по ID, 500 при прочих ошибках.

### Room Prices

Для каждого типа номера укажи одну цену на дату. Передавай дату в формате `YYYY-MM-DD`. Цена — строка от `"0"` до `"99999999.99"` с точностью до двух знаков после точки.

| Метод | Путь | Результат |
|---|---|---|
| POST | /room-prices | 201, созданная запись |
| GET | /room-prices | 200, массив записей |
| GET | /room-prices/{id} | 200, одна запись |
| PATCH | /room-prices/{id} | 200, обновлённая запись |
| DELETE | /room-prices/{id} | 204, без тела |

Пример POST. Все поля обязательны. В ответе сервер добавляет поле `id`.

```json
{"room_type_id": 1, "date": "2027-01-15", "price": "3500.00"}
```

Пример PATCH. Передай хотя бы одно поле. Пропущенные поля сохраняют свои значения.

```json
{"price": "3800.00"}
```

Ошибки — 400 при неверных данных, 404 при отсутствии записи по ID, 500 при прочих ошибках.

### Users

Учебный API без авторизации. Используй только тестовые данные на локальном сервере.

| Метод | Путь | Результат |
|---|---|---|
| POST | /users | 201, созданный пользователь |
| GET | /users | 200, массив пользователей |
| GET | /users/{id} | 200, один пользователь |
| PATCH | /users/{id} | 200, обновлённый пользователь |
| DELETE | /users/{id} | 204, без тела |

#### POST /users

Все четыре поля обязательны. Имя и фамилия содержат до 100 символов каждое.
Email уникален и содержит до 255 символов. Пустые строки и строки из одних пробелов запрещены.

```json
{"first_name":"Анна","last_name":"Иванова","email":"anna@example.org","password":"example-password"}
```

Пример ответа

```json
{"id":1,"first_name":"Анна","last_name":"Иванова","email":"anna@example.org","role":"user","created_at":"2027-01-15T12:00:00Z"}
```

#### PATCH /users/{id}

Передай хотя бы одно поле из POST. Пропущенные поля сохраняются.
Значение `null` запрещено. Пример изменения фамилии

```json
{"last_name":"Петрова"}
```

Сервер назначает роль `user`. Поля `id`, `role`, `created_at` доступны только для чтения.
Сервер хранит хеш пароля с индивидуальной солью. Ответы не содержат пароль или хеш.

Ошибки — 400 при неверном запросе или повторном email, 404 при отсутствии пользователя по ID, 500 при прочих ошибках.

### Bookings
### Booking Rooms

## Запуск проекта