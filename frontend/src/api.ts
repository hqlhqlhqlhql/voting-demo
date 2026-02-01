import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 5000
})

// 数据类型定义
export interface PollOption {
  id: number
  poll_id: number
  content: string
  vote_count: number
}

export interface Poll {
  id: number
  title: string
  options: PollOption[]
}

export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

// API 方法
export const pollsApi = {
  // 获取投票列表
  getPolls: () => api.get<ApiResponse<Poll[]>>('/polls'),

  // 获取投票详情
  getPollDetail: (id: number) => api.get<ApiResponse<Poll>>(`/polls/${id}`),

  // 创建投票
  createPoll: (data: { title: string; options: string[] }) =>
    api.post<ApiResponse<Poll>>('/polls', data),

  // 投票
  vote: (id: number, data: { username: string; optionId: number }) =>
    api.post<ApiResponse<Poll>>(`/polls/${id}/vote`, data),

  // 删除投票
  deletePoll: (id: number) => api.delete<ApiResponse>(`/polls/${id}`)
}
