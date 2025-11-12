import CredentialsProvider from "next-auth/providers/credentials"
import type { NextAuthConfig } from "next-auth"
import { API_BASE_URL } from "@/app/_api/types"

interface LoginResponse {
  data?: {
    access_token: string
    refresh_token: string
    wallet_id: string
  }
  error: boolean
  error_message?: string
}

interface RefreshResponse {
  data?: {
    access_token: string
    refresh_token: string
  }
  error: boolean
  error_message?: string
}

async function refreshAccessToken(refreshToken: string) {
  try {
    const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })

    const data: RefreshResponse = await response.json()

    if (!response.ok || data.error || !data.data) {
      throw new Error(data.error_message || 'Failed to refresh token')
    }

    return {
      access_token: data.data.access_token,
      refresh_token: data.data.refresh_token,
    }
  } catch (error) {
    console.error('Error refreshing access token:', error)
    throw error
  }
}

export const authOptions: NextAuthConfig = {
  providers: [
    CredentialsProvider({
      id: 'solana-wallet',
      name: 'Solana Wallet',
      credentials: {
        wallet_address: { type: "text" },
        signature: { type: "text" },
        nonce: { type: "text" },
        network: { type: "text" }
      },
      async authorize(credentials) {
        if (!credentials) {
          return null
        }

        try {
          const response = await fetch(`${API_BASE_URL}/auth/login/wallet`, {
            method: 'POST',
            headers: {
              'Content-Type': 'application/json',
            },
            body: JSON.stringify({
              wallet_address: credentials.wallet_address,
              signature: credentials.signature,
              nonce: credentials.nonce,
              network: credentials.network,
            }),
          })

          if (!response.ok) {
            const text = await response.text()
            console.error('Login request failed:', response.status, text)
            return null
          }

          const data: LoginResponse = await response.json()

          if (data.error || !data.data) {
            console.error('Login failed:', data.error_message)
            return null
          }

          return {
            id: data.data.wallet_id,
            access_token: data.data.access_token,
            refresh_token: data.data.refresh_token,
          }
        } catch (error) {
          console.error('Error during authorization:', error)
          return null
        }
      }
    })
  ],
  callbacks: {
    async jwt({ token, user, account }) {
      if (user && account) {
        return {
          ...token,
          access_token: user.access_token,
          refresh_token: user.refresh_token,
          wallet_id: user.id,
          accessTokenExpires: Date.now() + 60 * 60 * 1000,
        }
      }

      if (Date.now() < (token.accessTokenExpires as number)) {
        return token
      }

      try {
        const refreshed = await refreshAccessToken(token.refresh_token as string)
        return {
          ...token,
          access_token: refreshed.access_token,
          refresh_token: refreshed.refresh_token,
          accessTokenExpires: Date.now() + 60 * 60 * 1000,
        }
      } catch (error) {
        console.error('Error refreshing token:', error)
        return {
          ...token,
          error: 'RefreshAccessTokenError',
        }
      }
    },
    async session({ session, token }) {
      session.access_token = token.access_token as string
      session.wallet_id = token.wallet_id as string
      session.error = token.error as string | undefined
      return session
    }
  },
  pages: {
    signIn: '/',
  },
  session: {
    strategy: 'jwt' as const,
    maxAge: 30 * 24 * 60 * 60,
  },
  secret: process.env.NEXTAUTH_SECRET,
}
