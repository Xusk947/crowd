"use client"

import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { ChevronDown, ChevronUp } from "lucide-react"
import { SwaggerMethod } from "@/lib/swagger-parser"
import { FormValues } from "../_hooks/use-api-form"

type JsonPreviewProps = {
  formValues: FormValues
  methods: SwaggerMethod[]
}

export function JsonPreview({ formValues, methods }: JsonPreviewProps) {
  const t = useTranslations("EditApiForm")
  const [showJsonPreview, setShowJsonPreview] = useState(false)

  const jsonData = {
    ...formValues,
    methods: methods.map(method => ({
      method: method.method,
      endpoint: method.endpoint,
      summary: method.summary,
      description: method.description,
      call_price: method.call_price || "0",
      parameters: method.parameters,
      requestBody: method.requestBody,
      responses: method.responses,
      tags: method.tags
    }))
  }

  return (
    <Card className="mt-6 border-dashed">
      <CardHeader className="pb-3">
        <div className="flex items-center justify-between">
          <CardTitle className="text-sm font-medium text-muted-foreground">
            {t("jsonPreviewTitle")}
          </CardTitle>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => setShowJsonPreview(!showJsonPreview)}
            className="h-8 px-2"
          >
            {showJsonPreview ? (
              <>
                <ChevronUp className="h-4 w-4 mr-1" />
                {t("hide")}
              </>
            ) : (
              <>
                <ChevronDown className="h-4 w-4 mr-1" />
                {t("show")}
              </>
            )}
          </Button>
        </div>
      </CardHeader>
      {showJsonPreview && (
        <CardContent>
          <pre className="text-xs bg-muted p-4 rounded-md overflow-x-auto max-h-[500px] overflow-y-auto">
            {JSON.stringify(jsonData, null, 2)}
          </pre>
        </CardContent>
      )}
    </Card>
  )
}
