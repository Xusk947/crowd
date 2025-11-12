"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { Form } from "@/components/ui/form"
import { API } from "@/app/_api/apis"
import { SwaggerMethod } from "@/lib/swagger-parser"
import { ApiBasicInfo } from "@/app/[locale]/_components/api-form/api-basic-info"
import { ApiAuthentication } from "@/app/[locale]/_components/api-form/api-authentication"
import { SwaggerImportSection } from "@/app/[locale]/_components/api-form/swagger-import-section"
import { MethodsSection } from "@/app/[locale]/_components/api-form/methods-section"
import { ApiMethodFormValues } from "@/app/[locale]/_components/method-form"
import { FormActions } from "./form-actions"
import { JsonPreview } from "./json-preview"
import { MethodDialog } from "./method-dialog"
import { DeleteConfirmDialog } from "./delete-confirm-dialog"
import { useApiForm } from "../_hooks/use-api-form"
import { useApiMethods } from "../_hooks/use-api-methods"

type EditApiFormProps = {
  api: API
}

export default function EditApiForm({ api }: EditApiFormProps) {
  const router = useRouter()
  const [isMethodDialogOpen, setIsMethodDialogOpen] = useState(false)
  const [editingMethodIndex, setEditingMethodIndex] = useState<number | null>(null)

  const initialMethods: SwaggerMethod[] = (api.methods || []).map(method => ({
    summary: method.summary || "",
    description: method.description || "",
    endpoint: method.endpoint,
    method: method.http_method,
    tags: [],
    parameters: (method.parameters || []).map(param => ({
      name: param.name,
      in: param.in as "query" | "path" | "header" | "body",
      required: param.required || false,
      type: param.type || "string",
      description: param.description || ""
    })),
    responses: {},
    call_price: method.call_price || "0"
  }))

  const {
    form,
    isLoading,
    isDeleting,
    showDeleteDialog,
    setShowDeleteDialog,
    onSubmit,
    handleDelete,
  } = useApiForm(api)

  const {
    methods,
    isParsing,
    handleImportSwagger,
    handleDeleteMethod,
    handlePriceChange,
    handleMethodSubmit,
  } = useApiMethods(initialMethods)

  const handleAddMethod = () => {
    setEditingMethodIndex(null)
    setIsMethodDialogOpen(true)
  }

  const handleEditMethod = (index: number) => {
    setEditingMethodIndex(index)
    setIsMethodDialogOpen(true)
  }

  const onMethodSubmit = (values: ApiMethodFormValues) => {
    handleMethodSubmit(values, editingMethodIndex)
    setIsMethodDialogOpen(false)
    setEditingMethodIndex(null)
  }

  const handleSwaggerImport = async (swaggerUrl: string) => {
    await handleImportSwagger(swaggerUrl, (data) => {
      if (data.name && !form.getValues("name")) {
        form.setValue("name", data.name)
      }
      if (data.description && !form.getValues("description")) {
        form.setValue("description", data.description)
      }
      if (data.base_url && !form.getValues("base_url")) {
        form.setValue("base_url", data.base_url)
      }
    })
  }

  return (
    <>
      <Form {...form}>
        <form onSubmit={form.handleSubmit((values) => onSubmit(values, methods))} className="space-y-6">
          <SwaggerImportSection
            onImport={handleSwaggerImport}
            isParsing={isParsing}
          />

          <ApiBasicInfo form={form} />
          
          <ApiAuthentication form={form} />
          
          <MethodsSection
            methods={methods}
            onAddMethod={handleAddMethod}
            onEditMethod={handleEditMethod}
            onDeleteMethod={handleDeleteMethod}
            onPriceChange={handlePriceChange}
          />

          <FormActions
            isLoading={isLoading}
            isDeleting={isDeleting}
            onDelete={() => setShowDeleteDialog(true)}
            onCancel={() => router.back()}
          />

          <JsonPreview 
            formValues={form.getValues()} 
            methods={methods} 
          />
        </form>
      </Form>

      <MethodDialog
        isOpen={isMethodDialogOpen}
        onOpenChange={setIsMethodDialogOpen}
        editingMethodIndex={editingMethodIndex}
        methods={methods}
        onSubmit={onMethodSubmit}
      />

      <DeleteConfirmDialog
        isOpen={showDeleteDialog}
        onOpenChange={setShowDeleteDialog}
        isDeleting={isDeleting}
        apiName={api.name}
        onConfirm={handleDelete}
      />
    </>
  )
}
