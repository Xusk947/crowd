"use client"

import { UseFormReturn } from "react-hook-form"
import { FormField, FormItem, FormLabel, FormControl, FormDescription, FormMessage } from "@/components/ui/form"
import { Textarea } from "@/components/ui/textarea"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { ApiMethodFormValues } from "./types"

type RequestBodyTabProps = {
    form: UseFormReturn<ApiMethodFormValues>
}

export function RequestBodyTab({ form }: RequestBodyTabProps) {
    const requestBodyType = form.watch("request_body_type")

    return (
        <div className="space-y-4">
            <Card>
                <CardHeader>
                    <CardTitle className="text-lg">Request Body</CardTitle>
                    <CardDescription>Define the structure of the request payload</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <FormField
                        control={form.control}
                        name="request_body_type"
                        render={({ field }) => (
                            <FormItem>
                                <FormLabel>Body Type</FormLabel>
                                <Select onValueChange={field.onChange} defaultValue={field.value}>
                                    <FormControl>
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                    </FormControl>
                                    <SelectContent>
                                        <SelectItem value="none">None</SelectItem>
                                        <SelectItem value="json">JSON</SelectItem>
                                        <SelectItem value="form-data">Form Data</SelectItem>
                                        <SelectItem value="text">Plain Text</SelectItem>
                                        <SelectItem value="xml">XML</SelectItem>
                                    </SelectContent>
                                </Select>
                                <FormMessage />
                            </FormItem>
                        )}
                    />

                    {requestBodyType !== "none" && (
                        <>
                            <FormField
                                control={form.control}
                                name="request_body_schema"
                                render={({ field }) => (
                                    <FormItem>
                                        <FormLabel>Schema (Optional)</FormLabel>
                                        <FormControl>
                                            <Textarea
                                                placeholder={`{\n  "name": "string",\n  "email": "string"\n}`}
                                                className="font-mono text-sm min-h-[150px]"
                                                {...field}
                                            />
                                        </FormControl>
                                        <FormDescription>
                                            JSON schema or structure definition
                                        </FormDescription>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />

                            <FormField
                                control={form.control}
                                name="request_body_example"
                                render={({ field }) => (
                                    <FormItem>
                                        <FormLabel>Example (Optional)</FormLabel>
                                        <FormControl>
                                            <Textarea
                                                placeholder={`{\n  "name": "John Doe",\n  "email": "john@example.com"\n}`}
                                                className="font-mono text-sm min-h-[150px]"
                                                {...field}
                                            />
                                        </FormControl>
                                        <FormDescription>
                                            Example request body
                                        </FormDescription>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />
                        </>
                    )}
                </CardContent>
            </Card>
        </div>
    )
}
