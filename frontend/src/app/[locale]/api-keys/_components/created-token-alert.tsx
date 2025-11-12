"use client"

import { useTranslations } from "next-intl"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { CheckCircle2, Copy } from "lucide-react"

type CreatedTokenAlertProps = {
  token: string
  onDismiss: () => void
}

export function CreatedTokenAlert({ token, onDismiss }: CreatedTokenAlertProps) {
  const t = useTranslations("ApiKeys")

  const copyToClipboard = () => {
    navigator.clipboard.writeText(token)
  }

  return (
    <Alert className="border-green-200 bg-green-50 dark:border-green-900 dark:bg-green-950">
      <CheckCircle2 className="h-5 w-5 text-green-600 dark:text-green-400" />
      <AlertDescription>
        <p className="font-semibold mb-3 text-green-900 dark:text-green-100">{t("tokenCreated")}</p>
        <div className="flex items-center gap-2 bg-background border p-3 rounded-lg font-mono text-sm break-all shadow-sm">
          <code className="flex-1 text-xs">{token}</code>
          <Button 
            size="sm" 
            variant="ghost" 
            onClick={copyToClipboard}
            className="shrink-0 hover:bg-primary/10"
          >
            <Copy className="h-4 w-4" />
          </Button>
        </div>
        <p className="text-sm mt-3 text-amber-700 dark:text-amber-400 font-medium">
          ⚠️ {t("saveWarning")}
        </p>
        <Button 
          size="sm" 
          variant="outline" 
          className="mt-3" 
          onClick={onDismiss}
        >
          {t("dismiss")}
        </Button>
      </AlertDescription>
    </Alert>
  )
}
