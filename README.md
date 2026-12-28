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
### Room Prices
### Users
### Bookings
### Booking Rooms

## Запуск проекта