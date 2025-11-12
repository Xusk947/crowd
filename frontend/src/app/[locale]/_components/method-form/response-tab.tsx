"use client"

import { UseFormReturn } from "react-hook-form"
import { FormField, FormItem, FormLabel, FormControl, FormDescription, FormMessage } from "@/components/ui/form"
import { Textarea } from "@/components/ui/textarea"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { ApiMethodFormValues } from "./types"

type ResponseTabProps = {
    form: UseFormReturn<ApiMethodFormValues>
}

export function ResponseTab({ form }: ResponseTabProps) {
    return (
        <Card>
            <CardHeader>
                <CardTitle className="text-lg">Response</CardTitle>
                <CardDescription>Define the expected response structure</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                <FormField
                    control={form.control}
                    name="response_schema"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>Response Schema (Optional)</FormLabel>
                            <FormControl>
                                <Textarea
                                    placeholder={`{\n  "id": "string",\n  "name": "string",\n  "email": "string"\n}`}
                                    className="font-mono text-sm min-h-[150px]"
                                    {...field}
                                />
                            </FormControl>
                            <FormDescription>
                                JSON schema for the response
                            </FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />

                <FormField
                    control={form.control}
                    name="response_example"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>Response Example (Optional)</FormLabel>
                            <FormControl>
                                <Textarea
                                    placeholder={`{\n  "id": "123",\n  "name": "John Doe",\n  "email": "john@example.com"\n}`}
                                    className="font-mono text-sm min-h-[150px]"
                                    {...field}
                                />
                            </FormControl>
                            <FormDescription>
                                Example response body
                            </FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />
            </CardContent>
        </Card>
    )
}
