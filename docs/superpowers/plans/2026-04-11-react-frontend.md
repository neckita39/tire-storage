# React SPA Frontend — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace HTMX/Templ frontend with React SPA that provides real reactivity, instant navigation, and optimistic updates — while keeping the Go backend and storage layer unchanged.

**Architecture:** Go serves React static bundle (go:embed) + JSON API endpoints. Cookie-based auth. Server-rendered print page (Templ). Single Docker container.

**Tech Stack:** React 19, Vite, TypeScript, TanStack Query v5, React Router v7, Tailwind CSS 4, Vitest

**Spec:** `docs/superpowers/specs/2026-04-11-react-frontend-design.md`

---

### Task 1: Frontend scaffolding — Vite + React + TypeScript + Tailwind

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/tsconfig.json`
- Create: `frontend/tailwind.config.ts`
- Create: `frontend/index.html`
- Create: `frontend/src/main.tsx`
- Create: `frontend/src/App.tsx`
- Create: `frontend/src/index.css`
- Create: `frontend/src/types.ts`

- [ ] **Step 1: Initialize frontend project**

```bash
cd /Volumes/projects/tire-storage
mkdir -p frontend/src
cd frontend
npm create vite@latest . -- --template react-ts
```

Accept overwrite prompts if any. This creates package.json, vite.config.ts, tsconfig*.json, index.html, src/main.tsx.

- [ ] **Step 2: Install dependencies**

```bash
cd /Volumes/projects/tire-storage/frontend
npm install react-router-dom@7 @tanstack/react-query@5
npm install -D tailwindcss @tailwindcss/vite
```

- [ ] **Step 3: Configure Vite with Tailwind and API proxy**

Write `frontend/vite.config.ts`:
```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
      '/orders': 'http://localhost:8080',
    },
  },
  build: {
    outDir: 'dist',
  },
})
```

- [ ] **Step 4: Configure Tailwind CSS**

Write `frontend/src/index.css`:
```css
@import "tailwindcss";
```

- [ ] **Step 5: Write TypeScript types**

Write `frontend/src/types.ts`:
```typescript
export interface Order {
  id: number
  client_name: string
  client_phone: string
  client_address: string
  car_plate: string
  tire_name: string
  tire_condition: string
  quantity: number
  with_rims: boolean
  seasonality: '' | 'winter' | 'summer' | 'allseason'
  received_date: string  // YYYY-MM-DD
  storage_until: string | null
  price: number | null   // kopecks
  status: 'stored' | 'returned'
  returned_date: string | null
  consent_given: boolean
  notes: string
  created_by: number
  created_at: string
  updated_at: string
}

export interface OrdersResponse {
  orders: Order[]
  total: number
  stored: number
  returned: number
}

export interface User {
  id: number
  username: string
  role: 'super_admin' | 'admin'
  is_active: boolean
  created_at: string
}

export interface AuditEntry {
  id: number
  user_id: number | null
  username: string
  action: string
  entity_type: string
  entity_id: number | null
  details: string
  ip_address: string
  created_at: string
}

export interface Settings {
  company_name: string
  company_inn: string
  company_address: string
  company_phone: string
  company_email: string
}

export interface ApiError {
  error: string
  fields?: Record<string, string>
}
```

- [ ] **Step 6: Write minimal App.tsx**

Write `frontend/src/App.tsx`:
```tsx
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: 1, staleTime: 30_000 },
  },
})

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Routes>
          <Route path="*" element={<div className="p-8 text-stone-900">React SPA загружен</div>} />
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  )
}
```

- [ ] **Step 7: Update main.tsx entry point**

Write `frontend/src/main.tsx`:
```tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App'
import './index.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
```

- [ ] **Step 8: Update index.html**

Write `frontend/index.html`:
```html
<!DOCTYPE html>
<html lang="ru">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Хранение шин</title>
    <link rel="icon" type="image/svg+xml" href="/static/favicon.svg" />
  </head>
  <body class="bg-stone-50 min-h-screen">
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

- [ ] **Step 9: Verify frontend builds**

```bash
cd /Volumes/projects/tire-storage/frontend
npm run build
```

Expected: `dist/` folder with index.html, assets/*.js, assets/*.css. No errors.

- [ ] **Step 10: Add frontend to .gitignore and commit**

Add to root `.gitignore`:
```
frontend/node_modules/
frontend/dist/
```

```bash
git add -A && git commit -m "feat: React frontend scaffolding — Vite, TypeScript, Tailwind, TanStack Query"
```

---

### Task 2: API client + auth hooks

**Files:**
- Create: `frontend/src/api/client.ts`
- Create: `frontend/src/api/auth.ts`
- Create: `frontend/src/hooks/useAuth.tsx`

- [ ] **Step 1: Write API client (fetch wrapper)**

Write `frontend/src/api/client.ts`:
```typescript
import type { ApiError } from '../types'

const BASE = '/api'

export class ApiRequestError extends Error {
  status: number
  fields?: Record<string, string>

  constructor(message: string, status: number, fields?: Record<string, string>) {
    super(message)
    this.status = status
    this.fields = fields
  }
}

async function handleResponse<T>(res: Response): Promise<T> {
  if (res.status === 204) return undefined as T
  const data = await res.json()
  if (!res.ok) {
    const err = data as ApiError
    throw new ApiRequestError(err.error || 'Ошибка сервера', res.status, err.fields)
  }
  return data as T
}

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(BASE + path, { credentials: 'include' })
  return handleResponse<T>(res)
}

export async function apiPost<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(BASE + path, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  return handleResponse<T>(res)
}

export async function apiPut<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(BASE + path, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  return handleResponse<T>(res)
}

export async function apiPatch<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(BASE + path, {
    method: 'PATCH',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  return handleResponse<T>(res)
}

export async function apiDelete(path: string): Promise<void> {
  const res = await fetch(BASE + path, {
    method: 'DELETE',
    credentials: 'include',
  })
  if (!res.ok) {
    const data = await res.json()
    throw new ApiRequestError(data.error || 'Ошибка сервера', res.status)
  }
}
```

- [ ] **Step 2: Write auth API hooks**

Write `frontend/src/api/auth.ts`:
```typescript
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiGet, apiPost } from './client'
import type { User } from '../types'

interface AuthResponse { user: User }

export function useMe() {
  return useQuery({
    queryKey: ['me'],
    queryFn: () => apiGet<AuthResponse>('/me'),
    retry: false,
    staleTime: Infinity,
  })
}

export function useLogin() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: { username: string; password: string }) =>
      apiPost<AuthResponse>('/login', data),
    onSuccess: (data) => {
      qc.setQueryData(['me'], data)
    },
  })
}

export function useLogout() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => apiPost<void>('/logout'),
    onSuccess: () => {
      qc.setQueryData(['me'], null)
      qc.clear()
    },
  })
}
```

- [ ] **Step 3: Write auth context + protected routes**

Write `frontend/src/hooks/useAuth.tsx`:
```tsx
import { createContext, useContext, type ReactNode } from 'react'
import { Navigate, Outlet } from 'react-router-dom'
import { useMe } from '../api/auth'
import type { User } from '../types'

interface AuthCtx {
  user: User
}

const AuthContext = createContext<AuthCtx | null>(null)

export function useAuth(): AuthCtx {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be inside AuthProvider')
  return ctx
}

export function ProtectedRoute() {
  const { data, isLoading, isError } = useMe()

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-stone-50">
        <div className="text-stone-400">Загрузка...</div>
      </div>
    )
  }

  if (isError || !data?.user) {
    return <Navigate to="/login" replace />
  }

  return (
    <AuthContext.Provider value={{ user: data.user }}>
      <Outlet />
    </AuthContext.Provider>
  )
}

export function SuperAdminRoute() {
  const { user } = useAuth()
  if (user.role !== 'super_admin') {
    return <Navigate to="/orders" replace />
  }
  return <Outlet />
}
```

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: API client, auth hooks, protected routes"
```

---

### Task 3: Go JSON API — auth + orders + users + settings + audit

**Files:**
- Create: `internal/handler/api_auth.go`
- Create: `internal/handler/api_orders.go`
- Create: `internal/handler/api_users.go`
- Create: `internal/handler/api_settings.go`
- Create: `internal/handler/api_audit.go`
- Create: `internal/handler/spa.go`

This is the largest task. The API handlers reuse existing storage methods — they just return JSON instead of rendering Templ.

- [ ] **Step 1: Write api_auth.go**

Read existing `internal/handler/auth.go` for reference — reuse session logic but return JSON.

Key differences from old auth.go:
- `POST /api/login` → read JSON body (not form), return `{"user": {...}}` + set cookie
- `POST /api/logout` → destroy session, return 204
- `GET /api/me` → return current user from session, or 401
- Login limiter reused as-is

- [ ] **Step 2: Write api_orders.go**

Read existing `internal/handler/orders.go` for reference — reuse storage calls but parse/return JSON.

Key differences:
- `GET /api/orders` → read query params, call OrderStore.List + CountByStatus, return JSON
- `POST /api/orders` → read JSON body, validate, create, return `{"order": {...}}` 201
- `GET /api/orders/:id` → return `{"order": {...}}`
- `PUT /api/orders/:id` → read JSON body, validate, update, return `{"order": {...}}`
- `PATCH /api/orders/:id/status` → update status, return `{"order": {...}}`
- `DELETE /api/orders/:id` → delete, return 204
- Validation returns `{"error": "...", "fields": {...}}` 400
- Phone normalization from existing parseOrderForm

Order JSON serialization: add a helper `orderToJSON(order *model.Order) map[string]interface{}` that converts the Go struct to JSON-friendly format (dates as "YYYY-MM-DD" strings, price in kopecks, etc.)

- [ ] **Step 3: Write api_users.go, api_settings.go, api_audit.go**

Same pattern — read existing handlers, return JSON instead of Templ.

- [ ] **Step 4: Write spa.go — SPA fallback handler**

```go
package handler

import (
    "io/fs"
    "net/http"
    "strings"

    "github.com/labstack/echo/v4"
)

func SPAHandler(fsys fs.FS) echo.HandlerFunc {
    fileServer := http.FileServer(http.FS(fsys))
    return func(c echo.Context) error {
        path := c.Request().URL.Path

        // Try to serve the file directly
        f, err := fsys.Open(strings.TrimPrefix(path, "/"))
        if err == nil {
            f.Close()
            fileServer.ServeHTTP(c.Response(), c.Request())
            return nil
        }

        // Fallback to index.html for SPA routing
        c.Request().URL.Path = "/"
        fileServer.ServeHTTP(c.Response(), c.Request())
        return nil
    }
}
```

- [ ] **Step 5: Update cmd/server/main.go — new routing**

Replace old HTML handlers with API handlers. New route structure:

```go
// API routes
api := e.Group("/api")
api.POST("/login", h.APILogin)
api.POST("/logout", h.APILogout, requireAuth)
api.GET("/me", h.APIMe, requireAuth)

apiAuth := api.Group("", requireAuth, csrfMiddleware, auditMiddleware)
apiAuth.GET("/orders", h.APIOrdersList)
apiAuth.POST("/orders", h.APIOrderCreate)
apiAuth.GET("/orders/:id", h.APIOrderGet)
apiAuth.PUT("/orders/:id", h.APIOrderUpdate)
apiAuth.PATCH("/orders/:id/status", h.APIOrderUpdateStatus)
apiAuth.DELETE("/orders/:id", h.APIOrderDelete)

apiAdmin := apiAuth.Group("", requireSuperAdmin)
apiAdmin.GET("/users", h.APIUsersList)
// ... etc

// Server-rendered print (keep Templ)
e.GET("/orders/:id/print", h.OrderPrint, requireAuth)

// SPA fallback — serve React
e.GET("/*", SPAHandler(frontendFS))
```

For development (when frontend/dist doesn't exist), serve from filesystem. For production, use go:embed.

- [ ] **Step 6: Build and test Go backend**

```bash
CGO_ENABLED=1 go build -tags fts5 ./cmd/server/
CGO_ENABLED=1 go test -tags fts5 ./...
```

- [ ] **Step 7: Commit**

```bash
git add -A && git commit -m "feat: JSON API endpoints — auth, orders, users, settings, audit, SPA handler"
```

---

### Task 4: React shared components — Layout, Sidebar, Toast, ConfirmDialog, SlideOver

**Files:**
- Create: `frontend/src/components/Layout.tsx`
- Create: `frontend/src/components/Sidebar.tsx`
- Create: `frontend/src/components/Toast.tsx`
- Create: `frontend/src/components/ConfirmDialog.tsx`
- Create: `frontend/src/components/SlideOver.tsx`
- Create: `frontend/src/components/Badge.tsx`
- Create: `frontend/src/components/FormField.tsx`
- Create: `frontend/src/components/PhoneInput.tsx`

- [ ] **Step 1: Write Toast component and context**

Global toast state with context. Top-right corner. Auto-dismiss 4s. Stack.

- [ ] **Step 2: Write ConfirmDialog component**

Modal overlay, amber style, title + message + cancel/confirm buttons. Accept onConfirm callback.

- [ ] **Step 3: Write SlideOver component**

Right panel, backdrop, close on Escape/click-outside, transition animations. Content as children. Sticky footer area for buttons.

- [ ] **Step 4: Write Sidebar component**

Brand (tire icon + "Хранение шин" + ИП name), nav links with active state, user info + logout button. Role-based visibility for admin pages.

- [ ] **Step 5: Write Layout component**

Sidebar + main content area. Mobile: burger + overlay sidebar. Uses Outlet for nested routes.

- [ ] **Step 6: Write FormField, PhoneInput, Badge components**

- FormField: label + input + error message. Tailwind styled.
- PhoneInput: extends FormField with +7 mask.
- Badge: green/amber/red variants, fixed-width.

- [ ] **Step 7: Commit**

```bash
git add -A && git commit -m "feat: React shared components — Layout, Sidebar, Toast, ConfirmDialog, SlideOver"
```

---

### Task 5: React pages — Login, Orders, Users, Settings, Audit

**Files:**
- Create: `frontend/src/pages/LoginPage.tsx`
- Create: `frontend/src/pages/OrdersPage.tsx`
- Create: `frontend/src/pages/UsersPage.tsx`
- Create: `frontend/src/pages/SettingsPage.tsx`
- Create: `frontend/src/pages/AuditPage.tsx`
- Create: `frontend/src/api/orders.ts`
- Create: `frontend/src/api/users.ts`
- Create: `frontend/src/api/settings.ts`
- Create: `frontend/src/api/audit.ts`

- [ ] **Step 1: Write orders API hooks**

`frontend/src/api/orders.ts` — useOrders (with filters from URL params), useCreateOrder, useUpdateOrder, useDeleteOrder, useUpdateOrderStatus. All use TanStack Query with proper cache invalidation.

- [ ] **Step 2: Write OrdersPage**

The main page. Contains:
- Filters (top bar): universal search + field filters (№, ФИО, Телефон, Авто, Статус, Сезон) + "Найти" + "Сбросить"
- DataTable: columns, click row → open SlideOver with OrderForm
- SlideOver with OrderForm: create/edit, sticky save buttons, delete button (edit mode), phone mask
- Pagination with page_size selector (20/50/100)
- Optimistic updates for delete and status change
- "Печать" → window.open (new tab)

This is the most complex component. Break into sub-components: OrderFilters, OrderTable, OrderForm.

- [ ] **Step 3: Write LoginPage**

Centered card, username/password, submit → useLogin → redirect to /orders. Error display.

- [ ] **Step 4: Write users/settings/audit API hooks**

Simple CRUD hooks for each.

- [ ] **Step 5: Write UsersPage**

Table + slide-over form for create/edit. Deactivate/activate actions. No super_admin role in UI.

- [ ] **Step 6: Write SettingsPage**

Form with company fields. Save → toast.

- [ ] **Step 7: Write AuditPage**

Table with filters (date range, user, action). Pagination. Read-only.

- [ ] **Step 8: Wire all routes in App.tsx**

```tsx
<Routes>
  <Route path="/login" element={<LoginPage />} />
  <Route element={<ProtectedRoute />}>
    <Route element={<Layout />}>
      <Route path="/orders" element={<OrdersPage />} />
      <Route element={<SuperAdminRoute />}>
        <Route path="/users" element={<UsersPage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="/audit-log" element={<AuditPage />} />
      </Route>
    </Route>
  </Route>
  <Route path="*" element={<Navigate to="/orders" />} />
</Routes>
```

- [ ] **Step 9: Verify frontend builds and runs in dev mode**

```bash
cd /Volumes/projects/tire-storage/frontend
npm run dev
```

Open http://localhost:5173 — should show login page. API calls proxy to Go backend on :8080.

- [ ] **Step 10: Commit**

```bash
git add -A && git commit -m "feat: React pages — Orders, Login, Users, Settings, Audit with full CRUD"
```

---

### Task 6: Integration — Go embed + Dockerfile + cleanup

**Files:**
- Modify: `cmd/server/main.go` — add go:embed for frontend/dist
- Modify: `Dockerfile` — add Node.js build stage
- Modify: `.github/workflows/ci.yml` — add frontend build + test
- Delete: old Templ templates (except print.templ), old handlers, static HTMX/Alpine files

- [ ] **Step 1: Add go:embed for frontend**

In main.go or a new `frontend.go`:
```go
//go:embed all:frontend/dist
var frontendFS embed.FS
```

Pass `frontendFS` to SPAHandler. During development (if dist doesn't exist), fall back to file system.

- [ ] **Step 2: Update Dockerfile — 3-stage build**

Stage 1 (node): npm ci + npm run build → frontend/dist
Stage 2 (go): copy frontend/dist, go build with embed
Stage 3 (runtime): copy binary + migrations

- [ ] **Step 3: Delete old code**

Remove:
- `templates/layout.templ`, `templates/login.templ`, `templates/orders/list.templ`, `templates/orders/form.templ`, `templates/orders/rows.templ`
- `templates/users/`, `templates/settings.templ`, `templates/audit.templ`, `templates/privacy_policy.templ`
- `internal/handler/auth.go`, `internal/handler/orders.go`, `internal/handler/users.go`, `internal/handler/settings.go`, `internal/handler/audit.go`, `internal/handler/privacy.go`
- `static/htmx.min.js`, `static/alpine.min.js`, `static/input.css`, `static/output.css`
- `tailwind.config.js` (root level — Tailwind is now in frontend/)

Keep:
- `templates/orders/print.templ` + `internal/handler/print.go`
- `static/favicon.svg`
- All storage, middleware, model, config, crypto code

- [ ] **Step 4: Update CI workflow**

Add Node.js step before Go build:
```yaml
- uses: actions/setup-node@v4
  with:
    node-version: '22'
- run: cd frontend && npm ci && npm run build
```

- [ ] **Step 5: Local test — docker compose**

```bash
docker compose up -d --build
docker exec -it tire-storage-app /app/server create-admin
```

Open http://localhost — verify full SPA flow: login → orders → create → edit → delete → print → settings → users → audit → logout.

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -m "feat: Go embed React SPA, update Dockerfile, remove old Templ/HTMX code"
```

---

### Task 7: Local Playwright testing

**Files:**
- No new files — use Playwright MCP

- [ ] **Step 1: Start locally**

```bash
docker compose up -d --build
docker exec -it tire-storage-app /app/server create-admin
```

- [ ] **Step 2: Test with Playwright**

Test each flow:
1. Login page renders, login works
2. Orders page: empty state, create order, verify in table
3. Click row → slide-over opens with order data
4. Edit order → save → table updates reactively (no full refresh)
5. Filter by name → table filters
6. "Выдать" → status changes immediately
7. "Удалить" → confirm dialog → row disappears
8. "Печать" → opens in new tab with print layout
9. Settings page → save → toast
10. Mobile viewport (375x812) → burger menu works

- [ ] **Step 3: Fix any issues found**

- [ ] **Step 4: Final commit + push**

```bash
git add -A && git commit -m "fix: post-testing fixes"
git push origin main
```

---

## Verification

1. `cd frontend && npm run build` — no errors
2. `CGO_ENABLED=1 go build -tags fts5 ./cmd/server/` — compiles
3. `CGO_ENABLED=1 go test -tags fts5 ./...` — all tests pass
4. `docker compose up --build` — works
5. Full user flow works: login → CRUD → print → settings → logout
6. Mobile responsive
7. No page reloads during navigation
8. Optimistic updates on delete/status change
9. Toast notifications (top-right, auto-dismiss)
10. Confirm dialog only on delete
