import { useState } from "react"
import { useRouter } from "next/navigation"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import { updateAPI, deleteAPI, UpdateAPIRequest, API } from "@/app/_api/apis"
import { SwaggerMethod } from "@/lib/swagger-parser"

export function createFormSchema(t: (key: string) => string) {
  return z.object({
    name: z.string().min(2, t("validation.nameMin")).max(50, t("validation.nameMax")),
    base_url: z.string().url(t("validation.invalidUrl")),
    description: z.string().max(500, t("validation.descriptionMax")).optional(),
    documentation_url: z.string().url(t("validation.invalidDocUrl")),
    auth_type: z.enum(["none", "bearer", "basic", "api_key", "oauth2"]).optional(),
    auth_value: z.string().optional(),
    auth_header_name: z.string().optional(),
    tags: z.array(
      z.string()
        .regex(/^[a-zA-Z0-9\s\-_]+$/, t("validation.tagsRegex"))
        .min(2, t("validation.tagMin"))
    ).min(1, t("validation.tagsMin")).max(5, t("validation.tagsMax")),
  })
}

export type FormValues = z.infer<ReturnType<typeof createFormSchema>>

export function useApiForm(api: API) {
  const router = useRouter()
  const t = useTranslations("EditApiForm")
  const [isLoading, setIsLoading] = useState(false)
  const [isDeleting, setIsDeleting] = useState(false)
  const [showDeleteDialog, setShowDeleteDialog] = useState(false)

  const formSchema = createFormSchema(t)
  
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: api.name,
      base_url: api.base_url,
      description: api.description || "",
      documentation_url: api.documentation_url,
      auth_type: (api.auth_type as "none" | "bearer" | "basic" | "api_key" | "oauth2") || "none",
      auth_value: api.auth_value || "",
      auth_header_name: api.auth_header_name || "Authorization",
      tags: api.tags || [],
    },
  })

  const onSubmit = async (values: FormValues, methods: SwaggerMethod[]) => {
    if (methods.length === 0) {
      toast.error(t("toast.addMethodError"))
      return
    }

    setIsLoading(true)
    try {
      const apiMethods = methods.map(method => ({
        method: method.method,
        endpoint: method.endpoint,
        summary: method.summary,
        description: method.description || "",
        call_price: method.call_price || "0",
        parameters: method.parameters?.map(p => ({
          name: p.name,
          type: p.type,
          in: p.in,
          required: p.required,
          description: p.description || "",
        })) || [],
        responses: method.responses || {},
        tags: method.tags || [],
      }))

      const updateData: UpdateAPIRequest = {
        ...values,
        description: values.description || "",
        methods: apiMethods,
      }
      
      const result = await updateAPI(api.id, updateData)

      if (result.error) {
        throw new Error(result.error_message)
      }

      toast.success(t("toast.updateSuccess"), {
        description: t("toast.updateSuccessDescription", { 
          name: result.data?.name || "", 
          count: methods.length 
        }),
      })
      
      router.refresh()
    } catch (error) {
      console.error("Form submission error", error)
      toast.error(error instanceof Error ? error.message : t("Common.error"))
    } finally {
      setIsLoading(false)
    }
  }

  const handleDelete = async () => {
    setIsDeleting(true)
    try {
      const result = await deleteAPI(api.id)

      if (result.error) {
        throw new Error(result.error_message)
      }

      toast.success(t("toast.deleteSuccess"))
      router.push("/")
    } catch (error) {
      console.error("Delete error", error)
      toast.error(error instanceof Error ? error.message : t("toast.deleteFailed"))
    } finally {
      setIsDeleting(false)
      setShowDeleteDialog(false)
    }
  }

  return {
    form,
    isLoading,
    isDeleting,
    showDeleteDialog,
    setShowDeleteDialog,
    onSubmit,
    handleDelete,
  }
}
