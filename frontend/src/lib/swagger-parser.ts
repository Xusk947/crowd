import * as yaml from 'js-yaml'

export type SwaggerParameter = {
    name: string
    type: string
    required: boolean
    description?: string
    in: 'query' | 'path' | 'header' | 'body'
}

export type SwaggerMethod = {
    method: string
    endpoint: string
    summary: string
    description?: string
    parameters: SwaggerParameter[]
    requestBody?: {
        type: string
        schema?: string
        example?: string
    }
    responses?: {
        [statusCode: string]: {
            description: string
            schema?: string
            example?: string
        }
    }
    tags?: string[]
    call_price?: string
}

export type SwaggerSpec = {
    info: {
        title: string
        description?: string
        version: string
    }
    host?: string
    basePath?: string
    schemes?: string[]
    servers?: Array<{ url: string }>
    paths: {
        [path: string]: {
            [method: string]: Record<string, unknown>
        }
    }
}

function getTypeFromSchema(schema: Record<string, unknown> | undefined): string {
    if (!schema) return 'string'
    
    if (typeof schema.type === 'string') {
        return schema.type
    }
    
    if (schema.$ref) {
        return 'object'
    }
    
    if (schema.schema && typeof schema.schema === 'object') {
        return getTypeFromSchema(schema.schema as Record<string, unknown>)
    }
    
    return 'string'
}

function parseParameters(parameters: Array<Record<string, unknown>> = []): SwaggerParameter[] {
    return parameters.map(param => ({
        name: typeof param.name === 'string' ? param.name : '',
        type: getTypeFromSchema((param.schema as Record<string, unknown>) || param),
        required: Boolean(param.required),
        description: typeof param.description === 'string' ? param.description : undefined,
        in: (param.in as 'query' | 'path' | 'header' | 'body') || 'query',
    }))
}

function parseRequestBody(requestBody: Record<string, unknown> | undefined): SwaggerMethod['requestBody'] | undefined {
    if (!requestBody) return undefined

    const content = (requestBody.content as Record<string, unknown>) || {}
    const jsonContent = (content['application/json'] || content['*/*'] || Object.values(content)[0]) as Record<string, unknown> | undefined
    
    if (!jsonContent) return undefined

    return {
        type: 'json',
        schema: jsonContent.schema ? JSON.stringify(jsonContent.schema, null, 2) : undefined,
        example: jsonContent.example ? JSON.stringify(jsonContent.example, null, 2) : undefined,
    }
}

function parseResponses(responses: Record<string, unknown> | undefined): SwaggerMethod['responses'] {
    if (!responses) return {}

    const parsed: SwaggerMethod['responses'] = {}

    for (const [statusCode, response] of Object.entries(responses)) {
        const resp = response as Record<string, unknown>
        const content = (resp.content as Record<string, unknown>) || {}
        const jsonContent = (content['application/json'] || content['*/*'] || Object.values(content)[0]) as Record<string, unknown> | undefined

        parsed[statusCode] = {
            description: typeof resp.description === 'string' ? resp.description : '',
            schema: jsonContent?.schema ? JSON.stringify(jsonContent.schema, null, 2) : undefined,
            example: jsonContent?.example ? JSON.stringify(jsonContent.example, null, 2) : undefined,
        }
    }

    return parsed
}

export async function parseSwaggerSpec(url: string): Promise<{
    spec: SwaggerSpec
    methods: SwaggerMethod[]
    baseUrl: string
    apiName: string
    apiDescription?: string
}> {
    try {
        const response = await fetch(url)
        
        if (!response.ok) {
            throw new Error(`Failed to fetch Swagger spec: ${response.statusText}`)
        }

        const contentType = response.headers.get('content-type') || ''
        const text = await response.text()
        let spec: SwaggerSpec

        if (contentType.includes('yaml') || url.endsWith('.yml') || url.endsWith('.yaml')) {
            spec = yaml.load(text) as SwaggerSpec
        } else {
            try {
                spec = JSON.parse(text)
            } catch {
                spec = yaml.load(text) as SwaggerSpec
            }
        }

        const methods: SwaggerMethod[] = []
        
        for (const [path, pathItem] of Object.entries(spec.paths)) {
            const httpMethods = ['get', 'post', 'put', 'delete', 'patch', 'head', 'options']
            
            for (const method of httpMethods) {
                const operation = pathItem[method]
                if (!operation) continue

                const parameters = parseParameters(operation.parameters as Array<Record<string, unknown>> | undefined)
                const requestBody = parseRequestBody(operation.requestBody as Record<string, unknown> | undefined)
                const responses = parseResponses(operation.responses as Record<string, unknown> | undefined)

                const getSummary = (): string => {
                    if (typeof operation.summary === 'string' && operation.summary) return operation.summary
                    if (typeof operation.operationId === 'string' && operation.operationId) return operation.operationId
                    return `${method.toUpperCase()} ${String(path)}`
                }

                methods.push({
                    method: method.toUpperCase(),
                    endpoint: path,
                    summary: getSummary(),
                    description: typeof operation.description === 'string' ? operation.description : undefined,
                    parameters,
                    requestBody,
                    responses,
                    tags: Array.isArray(operation.tags) ? operation.tags as string[] : undefined,
                })
            }
        }

        let baseUrl = ''
        if (spec.servers && spec.servers.length > 0) {
            baseUrl = spec.servers[0].url
        } else if (spec.host) {
            const scheme = spec.schemes?.[0] || 'https'
            baseUrl = `${scheme}://${spec.host}${spec.basePath || ''}`
        }

        return {
            spec,
            methods,
            baseUrl,
            apiName: spec.info.title,
            apiDescription: spec.info.description,
        }
    } catch (error) {
        throw new Error(
            error instanceof Error 
                ? `Failed to parse Swagger spec: ${error.message}` 
                : 'Failed to parse Swagger spec'
        )
    }
}

export function convertSwaggerMethodToFormData(method: SwaggerMethod) {
    const queryParams = method.parameters
        .filter(p => p.in === 'query')
        .map(p => ({
            name: p.name,
            type: (p.type || 'string') as 'string' | 'number' | 'boolean' | 'object' | 'array',
            required: p.required,
            description: p.description || '',
            default_value: '',
        }))

    const pathParams = method.parameters
        .filter(p => p.in === 'path')
        .map(p => ({
            name: p.name,
            type: (p.type || 'string') as 'string' | 'number' | 'boolean' | 'object' | 'array',
            required: true,
            description: p.description || '',
            default_value: '',
        }))

    const headers = method.parameters
        .filter(p => p.in === 'header')
        .map(p => ({
            key: p.name,
            value: '',
            description: p.description || '',
        }))

    const successResponse = method.responses?.['200'] || method.responses?.['201']

    return {
        method: method.method as 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH' | 'HEAD' | 'OPTIONS',
        endpoint: method.endpoint,
        summary: method.summary,
        description: method.description || '',
        query_parameters: queryParams,
        path_parameters: pathParams,
        headers,
        request_body_type: (method.requestBody ? 'json' : 'none') as 'none' | 'json' | 'form-data' | 'text' | 'xml',
        request_body_schema: method.requestBody?.schema || '',
        request_body_example: method.requestBody?.example || '',
        response_schema: successResponse?.schema || '',
        response_example: successResponse?.example || '',
        tags: method.tags || [],
    }
}
