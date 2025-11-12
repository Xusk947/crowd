"use client"

import { useTranslations } from "next-intl"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Trash2 } from "lucide-react"
import type { ApiKey } from "@/app/_api/api-keys"

type ApiKeyCardProps = {
  apiKey: ApiKey
  onDelete: (id: string) => void
}

export function ApiKeyCard({ apiKey, onDelete }: ApiKeyCardProps) {
  const t = useTranslations("ApiKeys")

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString()
  }

  const handleDelete = () => {
    if (confirm(t("deleteConfirm"))) {
      onDelete(apiKey.id)
    }
  }

  return (
    <Card>
      <CardContent className="pt-6">
        <div className="flex items-start justify-between">
          <div className="flex-1">
            <div className="flex items-center gap-2 mb-1">
              <h3 className="font-semibold">{apiKey.name}</h3>
              <Badge variant={apiKey.is_active ? "default" : "secondary"}>
                {apiKey.is_active ? t("active") : t("inactive")}
              </Badge>
            </div>
            <div className="text-sm text-muted-foreground space-y-1">
              <p>
                {t("created")}: {formatDate(apiKey.created_at)}
              </p>
              {apiKey.last_used && (
                <p>
                  {t("lastUsed")}: {formatDate(apiKey.last_used)}
                </p>
              )}
              {!apiKey.last_used && <p className="text-amber-600">{t("neverUsed")}</p>}
            </div>
          </div>
          <Button size="sm" variant="destructive" onClick={handleDelete}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
