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

export type TaskStatus = 'todo' | 'doing' | 'blocked' | 'review' | 'done'
export type TaskPriority = 'low' | 'normal' | 'high'

export interface Task {
  id: number
  team_id: number
  team_name: string
  assignee_id: number
  assignee_name: string
  created_by: number
  title: string
  description: string
  priority: TaskPriority
  status: TaskStatus
  blocked_reason: string
  due_date: string | null
  week_start: string
  created_at: string
  updated_at: string
  done_at: string | null
  overdue: boolean
  comments_count: number
}

export interface TaskComment {
  id: number
  task_id: number
  author_id: number
  author_name: string
  body: string
  created_at: string
}

export interface TaskActivity {
  id: number
  task_id: number
  actor_id: number
  actor_name: string
  action: string
  field: string
  old_value: string
  new_value: string
  created_at: string
}

export interface TaskDetails {
  task: Task
  comments: TaskComment[]
  attachments: Attachment[]
  activity: TaskActivity[]
}

export interface TasksResponse {
  tasks: Task[]
}

export interface TaskResponse {
  task: Task
}

export interface PeopleResponse {
  people: User[]
}

export interface Attachment {
  id: number
  task_id: number
  uploader_id: number
  uploader_name: string
  original_name: string
  content_type: string
  size_bytes: number
  created_at: string
}

export type AnnouncementAudience = 'team' | 'leads' | 'everyone'

export interface Announcement {
  id: number
  author_id: number
  author_name: string
  team_id: number | null
  team_name: string
  title: string
  body: string
  audience: AnnouncementAudience
  seen_by: number
  seen_by_me: boolean
  created_at: string
}

export interface AnnouncementsResponse {
  announcements: Announcement[]
}

export interface AnnouncementResponse {
  announcement: Announcement
}

export interface NotificationItem {
  id: number
  type: string
  title: string
  body: string
  link: string
  read: boolean
  created_at: string
}

export interface NotificationsView {
  notifications: NotificationItem[]
  unread_count: number
}

export interface DashboardTotals {
  done: number
  in_progress: number
  blocked: number
  overdue: number
}

export interface TeamProgress {
  team_id: number
  team_name: string
  total: number
  done: number
  in_progress: number
  blocked: number
  overdue: number
}

export interface Dashboard {
  week_start: string
  totals: DashboardTotals
  teams: TeamProgress[]
  needs_attention: Task[]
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
