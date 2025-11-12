"use client"

import { useTranslations } from "next-intl"
import { Button } from "@/components/ui/button"
import { Loader2, Trash2 } from "lucide-react"

type FormActionsProps = {
  isLoading: boolean
  isDeleting: boolean
  onDelete: () => void
  onCancel: () => void
}

export function FormActions({ 
  isLoading, 
  isDeleting, 
  onDelete, 
  onCancel 
}: FormActionsProps) {
  const t = useTranslations("EditApiForm")
  const tCommon = useTranslations("Common")

  return (
    <div className="flex justify-between items-center gap-3 pt-4">
      <Button 
        type="button" 
        variant="destructive" 
        onClick={onDelete}
        disabled={isDeleting}
      >
        <Trash2 className="mr-2 h-4 w-4" />
        {t("deleteApi")}
      </Button>
      
      <div className="flex gap-3">
        <Button type="button" variant="outline" onClick={onCancel}>
          {tCommon("cancel")}
        </Button>
        <Button type="submit" disabled={isLoading}>
          {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
          {isLoading ? t("updating") : t("updateApi")}
        </Button>
      </div>
    </div>
  )
}
