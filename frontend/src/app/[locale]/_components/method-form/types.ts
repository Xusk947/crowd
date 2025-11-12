import { z } from "zod"

export const parameterSchema = z.object({
    name: z.string().min(1, "Parameter name is required"),
    type: z.enum(["string", "number", "boolean", "object", "array"]),
    required: z.boolean(),
    description: z.string().optional(),
    default_value: z.string().optional(),
})

export const headerSchema = z.object({
    key: z.string().min(1, "Header key is required"),
    value: z.string().min(1, "Header value is required"),
    description: z.string().optional(),
})

export const formSchema = z.object({
    method: z.enum(["GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"]),
    endpoint: z.string().min(1, "Endpoint path is required").regex(/^\//, "Endpoint must start with /"),
    summary: z.string().min(3, "Summary must be at least 3 characters").max(100),
    description: z.string().max(1000, "Description is too long").optional(),
    call_price: z.string().optional(),
    
    query_parameters: z.array(parameterSchema).optional(),
    path_parameters: z.array(parameterSchema).optional(),
    headers: z.array(headerSchema).optional(),
    
    request_body_type: z.enum(["none", "json", "form-data", "text", "xml"]),
    request_body_schema: z.string().optional(),
    request_body_example: z.string().optional(),
    
    response_example: z.string().optional(),
    response_schema: z.string().optional(),
    
    tags: z.array(z.string()).optional(),
})

export type ApiMethodFormValues = z.infer<typeof formSchema>
