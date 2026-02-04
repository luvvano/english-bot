import axios from 'axios'
import { useAuthStore } from '../store/auth'

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor - add auth token
api.interceptors.request.use(
  (config) => {
    const token = useAuthStore.getState().token
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor - handle auth errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().logout()
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default api

// API Types
export interface Chain {
  id: number
  title: string
  description: string
  slug: string
  difficulty: 'beginner' | 'intermediate' | 'advanced'
  is_premium: boolean
  is_published: boolean
  cover_image_url?: string
  order: number
  lessons_count: number
  created_at: string
  updated_at: string
}

export interface Lesson {
  id: number
  chain_id: number
  title: string
  content: string
  video_note_file_id?: string
  video_note_url?: string
  order: number
  duration_minutes: number
  created_at: string
  updated_at: string
}

export interface Test {
  id: number
  lesson_id: number
  title: string
  description?: string
  passing_score: number
  questions: Question[]
  created_at: string
  updated_at: string
}

export interface Question {
  id: number
  test_id: number
  text: string
  type: 'single' | 'multiple'
  options: Option[]
  order: number
}

export interface Option {
  id: number
  text: string
  is_correct: boolean
}

export interface User {
  id: number
  telegram_id: string
  username?: string
  first_name?: string
  last_name?: string
  is_premium: boolean
  premium_until?: string
  language_code?: string
  created_at: string
  last_active_at: string
}

export interface UserProgress {
  chain_id: number
  chain_title: string
  lessons_completed: number
  lessons_total: number
  tests_passed: number
  tests_total: number
  last_activity_at: string
}

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  per_page: number
  total_pages: number
}

export interface DashboardStats {
  total_users: number
  premium_users: number
  total_chains: number
  total_lessons: number
  active_users_today: number
  new_users_today: number
}

// API functions
export const chainsApi = {
  list: (params?: { search?: string; published?: boolean }) =>
    api.get<Chain[]>('/chains', { params }),
  
  get: (id: number) =>
    api.get<Chain>(`/chains/${id}`),
  
  create: (data: Partial<Chain>) =>
    api.post<Chain>('/chains', data),
  
  update: (id: number, data: Partial<Chain>) =>
    api.put<Chain>(`/chains/${id}`, data),
  
  delete: (id: number) =>
    api.delete(`/chains/${id}`),
  
  reorder: (ids: number[]) =>
    api.post('/chains/reorder', { chain_ids: ids }),

  uploadCover: (id: number, file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return api.post<{ url: string }>(`/chains/${id}/cover`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}

export const lessonsApi = {
  list: (chainId: number) =>
    api.get<Lesson[]>(`/chains/${chainId}/lessons`),
  
  get: (id: number) =>
    api.get<Lesson>(`/lessons/${id}`),
  
  create: (chainId: number, data: Partial<Lesson>) =>
    api.post<Lesson>(`/chains/${chainId}/lessons`, data),
  
  update: (id: number, data: Partial<Lesson>) =>
    api.put<Lesson>(`/lessons/${id}`, data),
  
  delete: (id: number) =>
    api.delete(`/lessons/${id}`),
  
  reorder: (chainId: number, ids: number[]) =>
    api.post(`/chains/${chainId}/lessons/reorder`, { lesson_ids: ids }),

  uploadVideoNote: (id: number, file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return api.post<{ file_id: string; url: string }>(`/lessons/${id}/video-note`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}

export const testsApi = {
  list: (lessonId: number) =>
    api.get<Test[]>(`/lessons/${lessonId}/tests`),
  
  get: (id: number) =>
    api.get<Test>(`/tests/${id}`),
  
  create: (lessonId: number, data: Partial<Test>) =>
    api.post<Test>(`/lessons/${lessonId}/tests`, data),
  
  update: (id: number, data: Partial<Test>) =>
    api.put<Test>(`/tests/${id}`, data),
  
  delete: (id: number) =>
    api.delete(`/tests/${id}`),
}

export const usersApi = {
  list: (params?: { page?: number; per_page?: number; search?: string }) =>
    api.get<PaginatedResponse<User>>('/users', { params }),
  
  get: (id: number) =>
    api.get<User>(`/users/${id}`),
  
  getProgress: (id: number) =>
    api.get<UserProgress[]>(`/users/${id}/progress`),
  
  grantPremium: (id: number, days: number) =>
    api.post(`/users/${id}/premium`, { days }),
  
  revokePremium: (id: number) =>
    api.delete(`/users/${id}/premium`),
}

export const dashboardApi = {
  getStats: () =>
    api.get<DashboardStats>('/dashboard/stats'),
}
