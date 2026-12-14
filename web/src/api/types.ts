export type Role = 'admin' | 'lead' | 'member' | 'viewer'

export interface User {
  id: number
  username: string
  display_name: string
  role: Role
  team_id: number | null
  team_name: string
  must_change_password: boolean
  disabled: boolean
  created_at: string
}

export interface Team {
  id: number
  name: string
}

export interface Meta {
  app_name: string
  timezone: string
  week_start: string
  work_days: string[]
}

export interface AuthResponse {
  user: User
  csrf_token: string
}

export interface UsersResponse {
  users: User[]
}

export interface UserResponse {
  user: User
}

export interface TeamsResponse {
  teams: Team[]
}

export interface TeamResponse {
  team: Team
}
