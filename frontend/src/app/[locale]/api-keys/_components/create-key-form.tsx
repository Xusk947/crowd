"use client"

import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Button } from "@/components/ui/button"
import { Alert, AlertDescription } from "@/components/ui/alert"

type CreateKeyFormProps = {
  loading: boolean
  error: string | null
  onSubmit: (name: string) => Promise<boolean>
  onCancel: () => void
}

export function CreateKeyForm({ loading, error, onSubmit, onCancel }: CreateKeyFormProps) {
  const t = useTranslations("ApiKeys")
  const [keyName, setKeyName] = useState("")

  const handleSubmit = async () => {
    const success = await onSubmit(keyName)
    if (success) {
      setKeyName("")
    }
  }

  return (
    <Card className="border-2 border-primary/50 bg-primary/5 shadow-sm">
      <CardHeader className="pb-3">
        <CardTitle className="text-lg font-semibold">{t("createNew")}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="keyName" className="text-sm font-medium">{t("keyName")}</Label>
          <Input
            id="keyName"
            placeholder={t("keyNamePlaceholder")}
            value={keyName}
            onChange={(e) => setKeyName(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && handleSubmit()}
            className="h-10"
          />
        </div>
        {error && (
          <Alert variant="destructive" className="py-2">
            <AlertDescription className="text-sm">{error}</AlertDescription>
          </Alert>
        )}
        <div className="flex gap-2 pt-2">
          <Button onClick={handleSubmit} disabled={loading} className="flex-1">
            {loading ? t("creating") : t("createButton")}
          </Button>
          <Button variant="outline" onClick={onCancel} className="flex-1">
            {t("cancel")}
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
