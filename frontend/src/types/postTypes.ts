export interface Post {
  id: number
  user_id: number
  title: string
  body: string
  favorites: number[]
  created_at: string
}

export interface CreatePostPayload {
  title: string
  body: string
}

export interface UpdatePostPayload {
  title?: string
  body?: string
}

export interface Posts {
  posts: Post[]
  page: number
  limit: number
  total: number
  hasNextPage: boolean
  hasPrevPage: boolean
}
