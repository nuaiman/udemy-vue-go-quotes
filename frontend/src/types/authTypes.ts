export interface User {
  id: number
  email: string
}

export interface Auth {
  user: User
  access_token: string
  refresh_token: string
}

export interface SignupAndLoginPayload {
  email: string
  password: string
}
