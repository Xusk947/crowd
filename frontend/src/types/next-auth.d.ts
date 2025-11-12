import 'next-auth'

declare module 'next-auth' {
  interface Session {
    access_token: string
    wallet_id: string
    error?: string
  }

  interface User {
    id: string
    access_token: string
    refresh_token: string
  }
}

declare module 'next-auth/jwt' {
  interface JWT {
    access_token: string
    refresh_token: string
    wallet_id: string
    accessTokenExpires: number
    error?: string
  }
}
