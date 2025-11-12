"use client"

import { useState } from "react"
import { useTranslations } from "next-intl"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Key, Plus, AlertCircle } from "lucide-react"
import { useApiKeys } from "../_hooks/use-api-keys"
import { CreateKeyForm } from "./create-key-form"
import { CreatedTokenAlert } from "./created-token-alert"
import { ApiKeysTable } from "./api-keys-table"
import { UsageInstructions } from "./usage-instructions"
import { McpConfigurator } from "./mcp-configurator"

export function ApiKeysManager() {
  const t = useTranslations("ApiKeys")
  const [showCreateForm, setShowCreateForm] = useState(false)

  const {
    keys,
    loading,
    error,
    createdToken,
    isAuthenticated,
    createKey,
    deleteKey,
    dismissCreatedToken,
    clearError,
  } = useApiKeys()

  const handleCreateKey = async (name: string) => {
    const success = await createKey(name)
    if (success) {
      setShowCreateForm(false)
    }
    return success
  }

  const handleCancelCreate = () => {
    setShowCreateForm(false)
    clearError()
  }

  if (!isAuthenticated) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>{t("title")}</CardTitle>
          <CardDescription>{t("description")}</CardDescription>
        </CardHeader>
        <CardContent>
          <Alert>
            <AlertCircle className="h-4 w-4" />
            <AlertDescription>{t("loginRequired")}</AlertDescription>
          </Alert>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="space-y-6">
      <Card className="border-none shadow-md">
        <CardHeader className="pb-4">
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="flex items-center gap-2 text-2xl">
                <Key className="h-6 w-6 text-primary" />
                {t("title")}
              </CardTitle>
              <CardDescription className="mt-2 text-base">{t("description")}</CardDescription>
            </div>
            <Button onClick={() => setShowCreateForm(!showCreateForm)} size="lg" className="gap-2">
              <Plus className="h-4 w-4" />
              {t("create")}
            </Button>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          {showCreateForm && (
            <CreateKeyForm
              loading={loading}
              error={error}
              onSubmit={handleCreateKey}
              onCancel={handleCancelCreate}
            />
          )}

          {createdToken && (
            <CreatedTokenAlert token={createdToken} onDismiss={dismissCreatedToken} />
          )}

          {keys.length === 0 ? (
            <Alert>
              <AlertDescription>{t("noKeys")}</AlertDescription>
            </Alert>
          ) : (
            <ApiKeysTable apiKeys={keys} onDelete={deleteKey} />
          )}
        </CardContent>
      </Card>

      <McpConfigurator apiKeys={keys} />

      <UsageInstructions />
    </div>
  )
}

