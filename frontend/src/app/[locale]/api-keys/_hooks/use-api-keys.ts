import { useState, useEffect, useCallback } from "react"
import { useSession } from "next-auth/react"
import { useTranslations } from "next-intl"
import {
  getApiKeys,
  createApiKey as createApiKeyAction,
  deleteApiKey as deleteApiKeyAction,
  type ApiKey,
} from "@/app/_api/api-keys"

export function useApiKeys() {
  const { status } = useSession()
  const t = useTranslations("ApiKeys.errors")

  const [keys, setKeys] = useState<ApiKey[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [createdToken, setCreatedToken] = useState<string | null>(null)
  const [createdKeyData, setCreatedKeyData] = useState<ApiKey | null>(null)

  const loadKeys = useCallback(async () => {
    try {
      const response = await getApiKeys()
      if (!response.error && response.data) {
        setKeys(response.data)
      }
    } catch (err) {
      console.error("Failed to load API keys:", err)
    }
  }, [])

  useEffect(() => {
    if (status === "authenticated") {
      loadKeys()
    }
  }, [status, loadKeys])

  const createKey = async (name: string) => {
    if (!name.trim()) {
      setError(t("nameRequired"))
      return false
    }

    setLoading(true)
    setError(null)

    try {
      const response = await createApiKeyAction({ name })

      if (!response.error && response.data) {
        const newKey: ApiKey = {
          id: response.data.id,
          name: response.data.name,
          is_active: response.data.is_active,
          created_at: response.data.created_at,
          last_used: null,
          expires_at: response.data.expires_at,
        }

        setCreatedKeyData(newKey)
        setCreatedToken(response.data.token)
        return true
      } else {
        setError(response.error_message || t("createFailed"))
        return false
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : t("createFailed"))
      return false
    } finally {
      setLoading(false)
    }
  }

  const dismissCreatedToken = () => {
    if (createdKeyData) {
      setKeys((prevKeys) => [createdKeyData, ...prevKeys])
    }
    setCreatedToken(null)
    setCreatedKeyData(null)
  }

  const deleteKey = async (id: string) => {
    try {
      const response = await deleteApiKeyAction(id)
      if (!response.error) {
        setKeys((prevKeys) => prevKeys.filter((key) => key.id !== id))
        return true
      }
      return false
    } catch (err) {
      console.error("Failed to delete API key:", err)
      return false
    }
  }

  return {
    keys,
    loading,
    error,
    createdToken,
    isAuthenticated: status === "authenticated",
    createKey,
    deleteKey,
    dismissCreatedToken,
    clearError: () => setError(null),
  }
}
