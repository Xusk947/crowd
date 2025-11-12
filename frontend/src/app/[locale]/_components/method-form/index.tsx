"use client"

import { useState } from "react"
import { toast } from "sonner"
import { useForm, useFieldArray } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { Button } from "@/components/ui/button"
import { Form } from "@/components/ui/form"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Loader2 } from "lucide-react"
import { SwaggerMethod } from "@/lib/swagger-parser"
import { ApiMethodFormValues, formSchema } from "./types"
import { MethodBasicInfo } from "./method-basic-info"
import { ParametersTab } from "./parameters-tab"
import { HeadersTab } from "./headers-tab"
import { RequestBodyTab } from "./request-body-tab"
import { ResponseTab } from "./response-tab"

type ApiMethodFormProps = {
    initialData?: Partial<SwaggerMethod>
    onSubmit: (values: ApiMethodFormValues) => void | Promise<void>
    onCancel?: () => void
    submitButtonText?: string
    isModal?: boolean
}

const getDefaultValues = (initialData?: Partial<SwaggerMethod>): ApiMethodFormValues => {
    if (initialData) {
        return {
            method: (initialData.method as any) || "GET",
            endpoint: initialData.endpoint || "/",
            summary: initialData.summary || "",
            description: initialData.description || "",
            call_price: (initialData as any).call_price || "0",
            query_parameters: initialData.parameters?.filter(p => p.in === 'query').map(p => ({
                name: p.name,
                type: p.type as any,
                required: p.required,
                description: p.description || "",
                default_value: "",
            })) || [],
            path_parameters: initialData.parameters?.filter(p => p.in === 'path').map(p => ({
                name: p.name,
                type: p.type as any,
                required: p.required,
                description: p.description || "",
                default_value: "",
            })) || [],
            headers: initialData.parameters?.filter(p => p.in === 'header').map(p => ({
                key: p.name,
                value: "",
                description: p.description || "",
            })) || [],
            request_body_type: initialData.requestBody ? "json" : "none",
            request_body_schema: initialData.requestBody?.schema || "",
            request_body_example: initialData.requestBody?.example || "",
            response_example: initialData.responses?.['200']?.example || initialData.responses?.['201']?.example || "",
            response_schema: initialData.responses?.['200']?.schema || initialData.responses?.['201']?.schema || "",
            tags: initialData.tags || [],
        }
    }

    return {
        method: "GET",
        endpoint: "",
        summary: "",
        description: "",
        call_price: "0",
        query_parameters: [],
        path_parameters: [],
        headers: [],
        request_body_type: "none",
        request_body_schema: "",
        request_body_example: "",
        response_example: "",
        response_schema: "",
        tags: [],
    }
}

export function ApiMethodForm({ 
    initialData, 
    onSubmit, 
    onCancel,
    submitButtonText = "Create Method",
    isModal = false
}: ApiMethodFormProps) {
    const [isLoading, setIsLoading] = useState(false)

    const form = useForm<ApiMethodFormValues>({
        resolver: zodResolver(formSchema),
        defaultValues: getDefaultValues(initialData),
    })

    const queryParams = useFieldArray({
        control: form.control,
        name: "query_parameters",
    })

    const pathParams = useFieldArray({
        control: form.control,
        name: "path_parameters",
    })

    // const headers = useFieldArray({
    //     control: form.control,
    //     name: "headers",
    // })

    async function handleSubmit(values: ApiMethodFormValues) {
        setIsLoading(true)
        try {
            await onSubmit(values)
            if (!isModal) {
                form.reset()
            }
        } catch (error) {
            console.error("Form submission error", error)
            toast.error(error instanceof Error ? error.message : "An error occurred")
        } finally {
            setIsLoading(false)
        }
    }

    return (
        <Form {...form}>
            <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
                <MethodBasicInfo form={form} />

                <Tabs defaultValue="parameters" className="w-full">
                    <TabsList className="flex w-full">
                        <TabsTrigger value="parameters" className="text-xs">Parameters</TabsTrigger>
                        {/* <TabsTrigger value="headers" className="text-xs">Headers</TabsTrigger> */}
                        <TabsTrigger value="request" className="text-xs">Request Body</TabsTrigger>
                        <TabsTrigger value="response" className="text-xs">Response</TabsTrigger>
                    </TabsList>

                    <TabsContent value="parameters" className="mt-4">
                        <ParametersTab form={form} queryParams={queryParams} pathParams={pathParams} />
                    </TabsContent>
{/* 
                    <TabsContent value="headers" className="mt-4">
                        <HeadersTab form={form} headers={headers} />
                    </TabsContent> */}

                    <TabsContent value="request" className="mt-4">
                        <RequestBodyTab form={form} />
                    </TabsContent>

                    <TabsContent value="response" className="mt-4">
                        <ResponseTab form={form} />
                    </TabsContent>
                </Tabs>

                <div className="flex justify-end gap-2 pt-3">
                    {onCancel && (
                        <Button type="button" variant="outline" onClick={onCancel}>
                            Cancel
                        </Button>
                    )}
                    <Button type="submit" disabled={isLoading}>
                        {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                        {submitButtonText}
                    </Button>
                </div>
            </form>
        </Form>
    )
}

export type { ApiMethodFormValues } from "./types"
