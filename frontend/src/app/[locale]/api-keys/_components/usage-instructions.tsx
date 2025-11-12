"use client"

import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { API_BASE_URL } from "@/app/_api/types"

export function UsageInstructions() {
  const t = useTranslations("ApiKeys.usage")

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("title")}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div>
          <h4 className="font-semibold mb-2">{t("headers")}</h4>
          <div className="bg-muted p-3 rounded font-mono text-sm space-y-1">
            <div>Authorization: Bearer sk_...</div>
            <div>Authorization: ApiKey sk_...</div>
            <div>X-API-Key: sk_...</div>
          </div>
        </div>
        <div>
          <h4 className="font-semibold mb-2">{t("example")}</h4>
          <pre className="bg-muted p-3 rounded text-sm overflow-x-auto">
            {`curl -X POST ${API_BASE_URL}/payment/execute \\
  -H "X-API-Key: sk_..." \\
  -H "Content-Type: application/json" \\
  -d '{
    "method_id": "uuid",
    "parameters": {"key": "value"}
  }'`}
          </pre>
        </div>
      </CardContent>
    </Card>
  )
}
