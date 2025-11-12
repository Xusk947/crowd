import { useState, useCallback } from "react"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import { SwaggerMethod, parseSwaggerSpec } from "@/lib/swagger-parser"
import { ApiMethodFormValues } from "@/app/[locale]/_components/method-form"

export function useApiMethods(initialMethods: SwaggerMethod[] = []) {
  const t = useTranslations("EditApiForm.toast")
  const [methods, setMethods] = useState<SwaggerMethod[]>(initialMethods)
  const [isParsing, setIsParsing] = useState(false)

  const handleImportSwagger = useCallback(async (
    swaggerUrl: string,
    updateFormFields: (data: { name?: string; description?: string; base_url?: string }) => void
  ) => {
    if (!swaggerUrl) {
      toast.error(t("enterSwaggerUrl"))
      return
    }

    setIsParsing(true)
    try {
      const parsedData = await parseSwaggerSpec(swaggerUrl)
      
      if (!parsedData) {
        throw new Error(t("swaggerParseError"))
      }

      updateFormFields({
        name: parsedData.apiName,
        description: parsedData.apiDescription,
        base_url: parsedData.baseUrl,
      })

      setMethods(prevMethods => [...prevMethods, ...parsedData.methods])
      toast.success(t("swaggerImported", { count: parsedData.methods.length }))
    } catch (error) {
      console.error("Swagger parsing error:", error)
      toast.error(error instanceof Error ? error.message : t("swaggerParseError"))
    } finally {
      setIsParsing(false)
    }
  }, [t])

  const handleDeleteMethod = useCallback((index: number) => {
    setMethods(methods => methods.filter((_, idx) => idx !== index))
    toast.success(t("methodRemoved"))
  }, [t])

  const handlePriceChange = useCallback((index: number, price: string) => {
    setMethods(methods => {
      const updatedMethods = [...methods]
      updatedMethods[index] = { ...updatedMethods[index], call_price: price }
      return updatedMethods
    })
  }, [])

  const handleMethodSubmit = useCallback((values: ApiMethodFormValues, editingIndex: number | null) => {
    const newMethod: SwaggerMethod = {
      method: values.method,
      endpoint: values.endpoint,
      summary: values.summary,
      description: values.description || "",
      parameters: [
        ...(values.query_parameters?.map(p => ({ ...p, in: "query" as const })) || []),
        ...(values.path_parameters?.map(p => ({ ...p, in: "path" as const })) || []),
        ...(values.headers?.map(h => ({ 
          name: h.key, 
          type: "string" as const, 
          in: "header" as const, 
          required: false, 
          description: h.description 
        })) || []),
      ],
      requestBody: values.request_body_type !== "none" ? {
        type: values.request_body_type,
        schema: values.request_body_schema || "",
        example: values.request_body_example || "",
      } : undefined,
      responses: {
        "200": {
          description: "Success",
          schema: values.response_schema || "",
          example: values.response_example || "",
        }
      },
      tags: values.tags || [],
    }

    if (editingIndex !== null) {
      setMethods(methods => {
        const updatedMethods = [...methods]
        updatedMethods[editingIndex] = newMethod
        return updatedMethods
      })
      toast.success(t("methodUpdated"))
    } else {
      setMethods(methods => [...methods, newMethod])
      toast.success(t("methodAdded"))
    }
  }, [t])

  return {
    methods,
    isParsing,
    handleImportSwagger,
    handleDeleteMethod,
    handlePriceChange,
    handleMethodSubmit,
  }
}
