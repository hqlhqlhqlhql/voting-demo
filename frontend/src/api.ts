import axios from 'axios'

// 创建 axios 实例
const api = axios.create({
  baseURL: '/api',
  timeout: 5000
})

// 请求拦截器：自动添加 token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器：处理 401
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Token 过期或无效，清除本地存储并跳转登录
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

// 数据类型定义
export interface User {
  id: number
  username: string
  role: string
  created_at: number
}

export interface PollOption {
  id: number
  poll_id: number
  content: string
  vote_count: number
}

export interface Poll {
  id: number
  title: string
  owner_id: number
  token: string
  show_result: boolean
  max_choices: number
  owner?: User
  options: PollOption[]
  vote_records?: VoteRecord[]
}

export interface VoteRecord {
  id: number
  poll_id: number
  option_id: number
  user_id: number
  user?: User
  created_at: number
}

export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

// 认证相关 API
export const authApi = {
  // 注册
  register: (data: { username: string; password: string }) =>
    api.post<ApiResponse<{ token: string; user: User }>>('/auth/register', data),

  // 登录
  login: (data: { username: string; password: string }) =>
    api.post<ApiResponse<{ token: string; user: User }>>('/auth/login', data),

  // 获取当前用户
  getCurrentUser: () =>
    api.get<ApiResponse<User>>('/auth/me')
}

// 投票相关 API
export const pollsApi = {
  // 获取我的投票列表
  getMyPolls: () => api.get<ApiResponse<Poll[]>>('/polls'),

  // 通过 Token 获取投票（公开接口）
  getPollByToken: (token: string) =>
    api.get<ApiResponse<Poll>>(`/polls/token/${token}`),

  // 获取投票详情
  getPollDetail: (id: number) =>
    api.get<ApiResponse<Poll>>(`/polls/${id}`),

  // 创建投票
  createPoll: (data: { title: string; options: string[]; show_result?: boolean; max_choices?: number }) =>
    api.post<ApiResponse<Poll>>('/polls', data),

  // 投票
  vote: (id: number, data: { optionIds: number[] }) =>
    api.post<ApiResponse<Poll>>(`/polls/${id}/vote`, data),

  // 删除投票
  deletePoll: (id: number) =>
    api.delete<ApiResponse>(`/polls/${id}`),

  // 获取投票结果（仅主人）
  getPollResults: (id: number) =>
    api.get<ApiResponse<Poll>>(`/polls/${id}/results`),

  // 获取投票记录（仅主人）
  getPollRecords: (id: number) =>
    api.get<ApiResponse<VoteRecord[]>>(`/polls/${id}/records`)
}

// 管理员 API
export const adminApi = {
  // 获取统计数据
  getStats: () =>
    api.get<ApiResponse<{ poll_count: number; user_count: number; vote_count: number }>>('/admin/stats'),

  // 获取用户列表
  getUsers: () =>
    api.get<ApiResponse<User[]>>('/admin/users'),

  // 删除用户
  deleteUser: (id: number) =>
    api.delete<ApiResponse>(`/admin/users/${id}`),

  // 删除所有投票
  deleteAllPolls: () =>
    api.delete<ApiResponse>('/admin/polls/all')
}

export default api
