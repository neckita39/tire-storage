# Спецификация: React SPA фронтенд

## Контекст

Текущий фронтенд на HTMX + Templ страдает от полных перезагрузок страниц, сломанного состояния Alpine.js после свопов, каскадного перерисовывания. Переходим на React SPA с JSON API.

## Стек

| Компонент | Технология |
|-----------|-----------|
| UI-фреймворк | React 19 |
| Сборка | Vite |
| Роутинг | React Router v7 |
| Запросы/кеш | TanStack Query v5 |
| Стили | Tailwind CSS 4 |
| Язык | TypeScript |
| Тесты фронта | Vitest + React Testing Library |

## Архитектура

```
Browser → Caddy (HTTPS) → Go server
                            ├── /api/*           → JSON API
                            ├── /orders/:id/print → серверный HTML (Templ)
                            └── /*               → index.html (React SPA)
```

- React собирается Vite в `frontend/dist/`
- Go embed'ит `frontend/dist/` через `//go:embed` — один бинарник
- Серверная печать остаётся (Templ шаблон для A4)

## Структура файлов

```
tire-storage/
├── frontend/                    # React SPA
│   ├── src/
│   │   ├── main.tsx             # Entry point
│   │   ├── App.tsx              # Router + Layout
│   │   ├── api/
│   │   │   ├── client.ts        # fetch wrapper с auth, CSRF, error handling
│   │   │   ├── orders.ts        # useOrders, useOrder, useCreateOrder, useUpdateOrder, useDeleteOrder
│   │   │   ├── users.ts         # useUsers, useCreateUser, etc.
│   │   │   ├── settings.ts      # useSettings, useUpdateSettings
│   │   │   ├── audit.ts         # useAuditLog
│   │   │   └── auth.ts          # useLogin, useLogout, useMe
│   │   ├── components/
│   │   │   ├── Layout.tsx        # Sidebar + main area
│   │   │   ├── Sidebar.tsx       # Навигация, бренд, юзер
│   │   │   ├── SlideOver.tsx     # Переиспользуемая панель справа
│   │   │   ├── ConfirmDialog.tsx # Модал подтверждения
│   │   │   ├── Toast.tsx         # Уведомления
│   │   │   ├── DataTable.tsx     # Переиспользуемая таблица с пагинацией
│   │   │   ├── FormField.tsx     # Input/Select с лейблом и ошибкой
│   │   │   ├── PhoneInput.tsx    # Маска +7 (XXX) XXX-XX-XX
│   │   │   └── Badge.tsx         # Статусный бейдж
│   │   ├── pages/
│   │   │   ├── LoginPage.tsx
│   │   │   ├── OrdersPage.tsx    # Грид + фильтры + slide-over форма
│   │   │   ├── UsersPage.tsx
│   │   │   ├── SettingsPage.tsx
│   │   │   └── AuditPage.tsx
│   │   ├── hooks/
│   │   │   └── useAuth.tsx       # Auth context + protected routes
│   │   └── types.ts              # TypeScript типы (Order, User, AuditEntry, Settings)
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── tailwind.config.ts
├── internal/
│   ├── handler/
│   │   ├── api_orders.go         # JSON API для orders
│   │   ├── api_users.go          # JSON API для users
│   │   ├── api_settings.go       # JSON API для settings
│   │   ├── api_audit.go          # JSON API для audit
│   │   ├── api_auth.go           # JSON API для login/logout/me
│   │   ├── print.go              # Серверная печать (Templ)
│   │   └── spa.go                # Serve index.html для SPA fallback
│   └── ... (storage, middleware, model — без изменений)
├── templates/
│   └── orders/
│       └── print.templ           # Единственный оставшийся шаблон
└── ...
```

## JSON API

### Аутентификация

```
POST /api/login     { username, password } → { user: {id, username, role} }  Set-Cookie: session
POST /api/logout    → 204                                                    Clear-Cookie
GET  /api/me        → { user: {id, username, role} } или 401
```

Cookie-сессия (httpOnly, secure, sameSite=strict) — как сейчас. Фронт не хранит токены.

### Orders

```
GET    /api/orders?search=&status=&seasonality=&client_name=&client_phone=&car_plate=&order_id=&page=1&page_size=20
  → { orders: [...], total: 342, stored: 215, returned: 127 }

POST   /api/orders     { ...fields }  → { order: {...} }  201
GET    /api/orders/:id                → { order: {...} }
PUT    /api/orders/:id  { ...fields } → { order: {...} }
PATCH  /api/orders/:id/status { status: "returned" } → { order: {...} }
DELETE /api/orders/:id                → 204
```

### Users

```
GET    /api/users                     → { users: [...] }
POST   /api/users      { username, password, role } → { user: {...} }  201
PUT    /api/users/:id   { username, password?, role } → { user: {...} }
PATCH  /api/users/:id/deactivate     → { user: {...} }
PATCH  /api/users/:id/activate       → { user: {...} }
```

Роль при создании через UI всегда "admin". Суперадмин — только через CLI.

### Settings

```
GET    /api/settings                  → { settings: { company_name, company_inn, ... } }
PUT    /api/settings    { ...fields } → { settings: {...} }
```

### Audit

```
GET    /api/audit-log?date_from=&date_to=&user_id=&action=&page=1&page_size=20
  → { entries: [...], total: 156 }
```

### Ошибки

Все ошибки в едином формате:
```json
{ "error": "Описание ошибки", "fields": { "client_name": "Обязательное поле" } }
```

HTTP-коды: 400 (валидация), 401 (не авторизован), 403 (нет доступа), 404 (не найдено), 500 (сервер).

## UX-поведение React SPA

### Навигация
- Sidebar всегда видна (десктоп), бургер на мобиле
- Переходы между страницами мгновенные (React Router, нет запроса к серверу)
- URL обновляется (History API) — можно шарить ссылки, обновлять страницу

### Orders Page
- Грид рендерится из кешированных данных (TanStack Query)
- Фильтры обновляют URL params → query автоматически рефетчит
- Клик по строке → SlideOver с формой (данные уже в кеше, мгновенно)
- Сохранение → invalidate query → грид обновляется реактивно (без полной перерисовки, только изменённая строка)
- Удаление → optimistic update (строка исчезает сразу, запрос в фоне)
- "Выдать" → optimistic update статуса
- "Печать" → `window.open('/orders/:id/print', '_blank')`

### Формы
- Кнопки сохранения sticky внизу slide-over (всегда видны)
- Валидация: клиентская (required, формат телефона) + серверная (ошибки в fields)
- После сохранения: панель закрывается, toast "Запись №X создана", грид обновился

### Toast
- Правый верхний угол
- Auto-dismiss 4 секунды
- Стек (несколько могут быть одновременно)

### Confirm
- Кастомный модал (не browser confirm)
- Только для удаления
- "Отметить как выдано" — без подтверждения

## Что удаляется

- `templates/layout.templ` — заменён React Layout
- `templates/login.templ` — заменён React LoginPage
- `templates/orders/list.templ` — заменён React OrdersPage
- `templates/orders/form.templ` — заменён React OrderForm в SlideOver
- `templates/orders/rows.templ` — заменён React OrderTable
- `templates/users/*` — заменён React UsersPage
- `templates/settings.templ` — заменён React SettingsPage
- `templates/audit.templ` — заменён React AuditPage
- `templates/privacy_policy.templ` — заменён React-компонентом
- `static/htmx.min.js` — не нужен
- `static/alpine.min.js` — не нужен
- `static/input.css` — Tailwind теперь в frontend/
- `internal/handler/auth.go` — заменён api_auth.go (JSON)
- `internal/handler/orders.go` — заменён api_orders.go (JSON)
- `internal/handler/users.go` — заменён api_users.go (JSON)
- `internal/handler/settings.go` — заменён api_settings.go (JSON)
- `internal/handler/audit.go` — заменён api_audit.go (JSON)

**Остаётся:**
- `templates/orders/print.templ` — серверная печать
- `internal/handler/print.go` — обслуживает печать
- Весь storage layer — без изменений
- Middleware (auth, audit, security) — адаптируется под JSON API
- Модели — без изменений

## Dockerfile

```dockerfile
# Stage 1: Frontend build
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Go build
FROM golang:1.24-alpine AS backend
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/frontend/dist ./frontend/dist
RUN CGO_ENABLED=1 go build -tags fts5 -ldflags="-s -w" -o server ./cmd/server/

# Stage 3: Runtime
FROM alpine:3.21
RUN apk add --no-cache libc6-compat
COPY --from=backend /app/server /app/server
COPY --from=backend /app/migrations /app/migrations
WORKDIR /app
EXPOSE 8080
CMD ["/app/server"]
```

## Визуальный стиль

Warm Workshop — без изменений:
- Фон: stone-50, sidebar белый, акцент amber-600
- Палитра stone для текста, emerald/amber для бейджей
- Кнопки текстом (не иконки/эмодзи)
- Tailwind CSS — те же утилиты
