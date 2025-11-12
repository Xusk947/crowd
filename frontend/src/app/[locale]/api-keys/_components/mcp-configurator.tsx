"use client"

import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Button } from "@/components/ui/button"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Copy, CheckCircle2, Settings } from "lucide-react"
import type { ApiKey } from "@/app/_api/api-keys"

type McpConfiguratorProps = {
  apiKeys: ApiKey[]
}

export function McpConfigurator({ apiKeys }: McpConfiguratorProps) {
  const t = useTranslations("ApiKeys.mcp")
  const tInstructions = useTranslations("ApiKeys.mcp.instructions")
  const [selectedKeyId, setSelectedKeyId] = useState<string>("")
  const [copied, setCopied] = useState(false)

  const selectedKey = apiKeys.find((key) => key.id === selectedKeyId)
  const mcpServerUrl = process.env.NEXT_PUBLIC_MCP_SERVER_HOST || "http://localhost:8000"

  const generateConfig = () => {
    if (!selectedKey) return ""

    const config = {
      "crown-ai-marketplace": {
        disabledTools: [],
        headers: {
          "Content-Type": "application/json",
          "X-Api-Key": `sk_your_api_key_here`,
        },
        serverUrl: `${mcpServerUrl}/discovery/mcp`,
      },
    }

    return JSON.stringify(config, null, 2)
  }

  const copyToClipboard = () => {
    const config = generateConfig()
    if (config) {
      navigator.clipboard.writeText(config)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    }
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center gap-2">
          <Settings className="h-5 w-5" />
          <div>
            <CardTitle>{t("title")}</CardTitle>
            <CardDescription className="mt-2">{t("description")}</CardDescription>
          </div>
        </div>
      </CardHeader>
      <CardContent className="space-y-6">
        <div className="space-y-4">
          <div>
            <label className="text-sm font-medium mb-2 block">{t("selectKey")}</label>
            <Select value={selectedKeyId} onValueChange={setSelectedKeyId}>
              <SelectTrigger>
                <SelectValue placeholder={t("selectKeyPlaceholder")} />
              </SelectTrigger>
              <SelectContent>
                {apiKeys.length === 0 ? (
                  <div className="p-2 text-sm text-muted-foreground">{t("noKeysAvailable")}</div>
                ) : (
                  apiKeys.map((key) => (
                    <SelectItem key={key.id} value={key.id}>
                      {key.name}
                    </SelectItem>
                  ))
                )}
              </SelectContent>
            </Select>
          </div>

          {selectedKey && (
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <div>
                  <h4 className="font-semibold text-sm">{t("configTitle")}</h4>
                  <p className="text-xs text-muted-foreground mt-1">{t("configDescription")}</p>
                </div>
                <Button size="sm" onClick={copyToClipboard} variant={copied ? "default" : "outline"}>
                  {copied ? (
                    <>
                      <CheckCircle2 className="mr-2 h-4 w-4" />
                      {t("copied")}
                    </>
                  ) : (
                    <>
                      <Copy className="mr-2 h-4 w-4" />
                      {t("copyConfig")}
                    </>
                  )}
                </Button>
              </div>

              <pre className="bg-muted p-4 rounded-lg text-xs overflow-x-auto">
                <code>{generateConfig()}</code>
              </pre>

              <Alert>
                <AlertDescription>
                  <div className="space-y-2">
                    <p className="font-semibold text-sm">{tInstructions("title")}</p>
                    <ol className="list-decimal list-inside space-y-1 text-sm">
                      <li>{tInstructions("step1")}</li>
                      <li>{tInstructions("step2")}</li>
                      <li>{tInstructions("step3")}</li>
                      <li>{tInstructions("step4")}</li>
                      <li>{tInstructions("step5")}</li>
                    </ol>
                    <div className="mt-3 pt-3 border-t space-y-1 text-xs text-muted-foreground">
                      <p>• {tInstructions("cursor")}</p>
                      <p>• {tInstructions("vscode")}</p>
                      <p>• {tInstructions("windsurf")}</p>
                    </div>
                  </div>
                </AlertDescription>
              </Alert>
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
