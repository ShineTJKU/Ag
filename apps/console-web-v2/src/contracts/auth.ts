export interface AuthUser {
  id: number
  username: string
  display_name: string
  email: string | null
  phone: string | null
  status: 'ACTIVE' | 'DISABLED'
  last_login_at?: string | null
  permissions: string[]
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  access_token: string
  token_type: string
  user: AuthUser
}

export interface LogoutResponse {
  message: string
  revoked?: boolean
}
