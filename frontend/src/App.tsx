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
          <Route path="*" element={
            <div className="min-h-screen flex items-center justify-center bg-stone-50">
              <div className="text-center">
                <h1 className="text-2xl font-bold text-stone-900 mb-2">Хранение шин</h1>
                <p className="text-stone-500">React SPA загружен</p>
              </div>
            </div>
          } />
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  )
}
