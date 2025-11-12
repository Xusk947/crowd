"use client"

import { useTranslations } from "next-intl"
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { ApiMethodForm, ApiMethodFormValues } from "@/app/[locale]/_components/method-form"
import { SwaggerMethod } from "@/lib/swagger-parser"

type MethodDialogProps = {
  isOpen: boolean
  onOpenChange: (open: boolean) => void
  editingMethodIndex: number | null
  methods: SwaggerMethod[]
  onSubmit: (values: ApiMethodFormValues) => void
}

export function MethodDialog({ 
  isOpen, 
  onOpenChange, 
  editingMethodIndex, 
  methods, 
  onSubmit 
}: MethodDialogProps) {
  const t = useTranslations("EditApiForm")

  const isEditing = editingMethodIndex !== null
  const initialData = isEditing ? methods[editingMethodIndex] : undefined

  return (
    <Dialog open={isOpen} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>
            {isEditing ? t("methodDialogTitleEdit") : t("methodDialogTitleAdd")}
          </DialogTitle>
        </DialogHeader>
        <ApiMethodForm
          initialData={initialData}
          onSubmit={onSubmit}
          onCancel={() => onOpenChange(false)}
          submitButtonText={isEditing ? t("updateMethod") : t("addMethod")}
          isModal={true}
        />
      </DialogContent>
    </Dialog>
  )
}
