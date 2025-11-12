"use client"
import { useState, useCallback } from "react"
import { toast } from "sonner"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Form } from "@/components/ui/form"
import { createAPI, CreateAPIRequest } from "@/app/_api/apis"
import { Loader2, ChevronDown, ChevronUp } from "lucide-react"
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { ApiMethodForm, ApiMethodFormValues } from "./method-form"
import { SwaggerMethod, parseSwaggerSpec } from "@/lib/swagger-parser"
import { ApiBasicInfo } from "./api-form/api-basic-info"
import { ApiAuthentication } from "./api-form/api-authentication"
import { SwaggerImportSection } from "./api-form/swagger-import-section"
import { MethodsSection } from "./api-form/methods-section"

const formSchema = z.object({
    name: z.string().min(2, "Name must be at least 2 characters").max(50),
    base_url: z.string().url("Please enter a valid URL"),
    description: z.string().max(500, "Description is too long").optional(),
    documentation_url: z.string().url("Please enter a valid documentation URL"),
    auth_type: z.enum(["none", "bearer", "basic", "api_key", "oauth2"]).optional(),
    auth_value: z.string().optional(),
    auth_header_name: z.string().optional(),
    tags: z.array(
        z.string()
            .regex(/^[a-zA-Z0-9\s\-_]+$/, "Tags must contain only English letters, numbers, spaces, hyphens and underscores")
            .min(2, "Tag must be at least 2 characters")
    ).min(1, "Please add at least one tag").max(5, "You can add up to 5 tags"),
});

type FormValues = z.infer<typeof formSchema>;

export default function CreateApiForm() {
    const router = useRouter()
    const params = useParams()
    const locale = params.locale as string
    const [isLoading, setIsLoading] = useState(false)
    const [methods, setMethods] = useState<SwaggerMethod[]>([])
    const [isMethodDialogOpen, setIsMethodDialogOpen] = useState(false)
    const [editingMethodIndex, setEditingMethodIndex] = useState<number | null>(null)
    const [isParsing, setIsParsing] = useState(false)
    const [showJsonPreview, setShowJsonPreview] = useState(false)

    const form = useForm<FormValues>({
        resolver: zodResolver(formSchema),
        defaultValues: {
            name: "",
            base_url: "",
            description: "",
            documentation_url: "",
            auth_type: "none",
            auth_value: "",
            auth_header_name: "Authorization",
            tags: [],
        },
    })

    const handleAddMethod = () => {
        setEditingMethodIndex(null)
        setIsMethodDialogOpen(true)
    }

    const handleImportSwagger = useCallback(async (swaggerUrl: string) => {
        if (!swaggerUrl) {
            toast.error('Please enter a Swagger URL')
            return
        }

        setIsParsing(true)
        try {
            const parsedData = await parseSwaggerSpec(swaggerUrl)
            
            if (!parsedData) {
                throw new Error('Failed to parse Swagger specification')
            }

            // Auto-fill form fields if not already filled
            if (!form.getValues('name') && parsedData.apiName) {
                form.setValue('name', parsedData.apiName)
            }
            if (!form.getValues('description') && parsedData.apiDescription) {
                form.setValue('description', parsedData.apiDescription)
            }
            if (!form.getValues('base_url') && parsedData.baseUrl) {
                form.setValue('base_url', parsedData.baseUrl)
            }

            // Add imported methods
            setMethods(prevMethods => [...prevMethods, ...parsedData.methods])
            toast.success(`Imported ${parsedData.methods.length} methods from Swagger`)
        } catch (error) {
            console.error('Swagger parsing error:', error)
            toast.error(error instanceof Error ? error.message : 'Failed to parse Swagger specification')
        } finally {
            setIsParsing(false)
        }
    }, [form])

    const handleEditMethod = (index: number) => {
        setEditingMethodIndex(index)
        setIsMethodDialogOpen(true)
    }

    const handleDeleteMethod = (index: number) => {
        setMethods(methods.filter((_, idx) => idx !== index))
        toast.success('Method removed')
    }

    const handlePriceChange = (index: number, price: string) => {
        const updatedMethods = [...methods]
        updatedMethods[index] = { ...updatedMethods[index], call_price: price }
        setMethods(updatedMethods)
    }

    const handleMethodSubmit = (values: ApiMethodFormValues) => {
        const newMethod: SwaggerMethod = {
            method: values.method,
            endpoint: values.endpoint,
            summary: values.summary,
            description: values.description || '',
            parameters: [
                ...(values.query_parameters?.map(p => ({ ...p, in: 'query' as const })) || []),
                ...(values.path_parameters?.map(p => ({ ...p, in: 'path' as const })) || []),
                ...(values.headers?.map(h => ({ name: h.key, type: 'string' as const, in: 'header' as const, required: false, description: h.description })) || []),
            ],
            requestBody: values.request_body_type !== 'none' ? {
                type: values.request_body_type,
                schema: values.request_body_schema || '',
                example: values.request_body_example || '',
            } : undefined,
            responses: {
                '200': {
                    description: 'Success',
                    schema: values.response_schema || '',
                    example: values.response_example || '',
                }
            },
            tags: values.tags || [],
        }

        if (editingMethodIndex !== null) {
            const updatedMethods = [...methods]
            updatedMethods[editingMethodIndex] = newMethod
            setMethods(updatedMethods)
            toast.success('Method updated')
        } else {
            setMethods([...methods, newMethod])
            toast.success('Method added')
        }

        setIsMethodDialogOpen(false)
        setEditingMethodIndex(null)
    }

    async function onSubmit(values: FormValues) {
        console.log('onSubmit called with values:', values)
        console.log('Methods:', methods)
        
        if (methods.length === 0) {
            toast.error('Please add at least one API method')
            return
        }

        setIsLoading(true)
        try {
            const apiMethods = methods.map(method => ({
                method: method.method,
                endpoint: method.endpoint,
                summary: method.summary,
                description: method.description || '',
                call_price: method.call_price || '0',
                parameters: method.parameters?.map(p => ({
                    name: p.name,
                    type: p.type,
                    in: p.in,
                    required: p.required,
                    description: p.description || '',
                })) || [],
                responses: method.responses || {},
                tags: method.tags || [],
            }))

            const apiData: CreateAPIRequest = {
                ...values,
                description: values.description || '',
                methods: apiMethods,
            }
            
            const result = await createAPI(apiData)

            console.log('API Creation Result:', result)

            if (result.error) {
                throw new Error(result.error_message)
            }

            const apiId = result.data?.id
            console.log('API ID:', apiId)

            toast.success('API created successfully!', {
                description: `The API '${result.data?.name}' is now available with ${methods.length} methods.`,
            })
            
            // Redirect to edit page
            if (apiId) {
                console.log('Redirecting to:', `/${locale}/apis/${apiId}`)
                router.push(`/${locale}/apis/${apiId}`)
            } else {
                console.error('No API ID in response:', result)
                toast.error('API created but redirect failed - no ID returned')
            }
        } catch (error) {
            console.error('Form submission error', error)
            toast.error(error instanceof Error ? error.message : 'An unexpected error occurred.')
        } finally {
            setIsLoading(false)
        }
    }

    return (
        <>
            <Form {...form}>
                <form onSubmit={form.handleSubmit(onSubmit, (errors) => {
                    console.log('Form validation errors:', errors)
                    toast.error('Please fix form errors before submitting')
                })} className="space-y-6">
                    <SwaggerImportSection
                        onImport={handleImportSwagger}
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

                    <div className="flex justify-end gap-3 pt-4">
                        <Button type="button" variant="outline" onClick={() => form.reset()}>
                            Reset
                        </Button>
                        <Button type="submit" disabled={isLoading}>
                            {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                            {isLoading ? "Creating..." : "Create API"}
                        </Button>
                    </div>

                    <Card className="mt-6 border-dashed">
                        <CardHeader className="pb-3">
                            <div className="flex items-center justify-between">
                                <CardTitle className="text-sm font-medium text-muted-foreground">
                                    Complete API JSON Preview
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
                                            Hide
                                        </>
                                    ) : (
                                        <>
                                            <ChevronDown className="h-4 w-4 mr-1" />
                                            Show
                                        </>
                                    )}
                                </Button>
                            </div>
                        </CardHeader>
                        {showJsonPreview && (
                            <CardContent>
                                <pre className="text-xs bg-muted p-4 rounded-md overflow-x-auto max-h-[500px] overflow-y-auto">
                                    {JSON.stringify({
                                        ...form.getValues(),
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
                                    }, null, 2)}
                                </pre>
                            </CardContent>
                        )}
                    </Card>
                </form>
            </Form>

            <Dialog open={isMethodDialogOpen} onOpenChange={setIsMethodDialogOpen}>
                <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            {editingMethodIndex !== null ? 'Edit API Method' : 'Add API Method'}
                        </DialogTitle>
                    </DialogHeader>
                    <ApiMethodForm
                        initialData={editingMethodIndex !== null ? methods[editingMethodIndex] : undefined}
                        onSubmit={handleMethodSubmit}
                        onCancel={() => setIsMethodDialogOpen(false)}
                        submitButtonText={editingMethodIndex !== null ? 'Update Method' : 'Add Method'}
                        isModal={true}
                    />
                </DialogContent>
            </Dialog>
        </>
    )
}