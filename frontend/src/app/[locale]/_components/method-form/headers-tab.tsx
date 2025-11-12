"use client"

import { UseFormReturn, UseFieldArrayReturn } from "react-hook-form"
import { FormField, FormItem, FormLabel, FormControl, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Plus, Trash2 } from "lucide-react"
import { ApiMethodFormValues } from "./types"

type HeadersTabProps = {
    form: UseFormReturn<ApiMethodFormValues>
    headers: UseFieldArrayReturn<ApiMethodFormValues, "headers">
}

export function HeadersTab({ form, headers }: HeadersTabProps) {
    return (
        <Card>
            <CardHeader>
                <CardTitle className="text-lg">Request Headers</CardTitle>
                <CardDescription>Custom headers for this endpoint</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                {headers.fields.map((field, index) => (
                    <div key={field.id} className="grid grid-cols-12 gap-3 items-start p-4 border rounded-lg">
                        <FormField
                            control={form.control}
                            name={`headers.${index}.key`}
                            render={({ field }) => (
                                <FormItem className="col-span-3">
                                    <FormLabel>Key</FormLabel>
                                    <FormControl>
                                        <Input placeholder="X-API-Key" {...field} />
                                    </FormControl>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />

                        <FormField
                            control={form.control}
                            name={`headers.${index}.value`}
                            render={({ field }) => (
                                <FormItem className="col-span-3">
                                    <FormLabel>Value</FormLabel>
                                    <FormControl>
                                        <Input placeholder="your-api-key" {...field} />
                                    </FormControl>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />

                        <FormField
                            control={form.control}
                            name={`headers.${index}.description`}
                            render={({ field }) => (
                                <FormItem className="col-span-5">
                                    <FormLabel>Description</FormLabel>
                                    <FormControl>
                                        <Input placeholder="API authentication key" {...field} />
                                    </FormControl>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />

                        <div className="col-span-1 pt-8">
                            <Button
                                type="button"
                                variant="destructive"
                                size="icon"
                                onClick={() => headers.remove(index)}
                            >
                                <Trash2 className="h-4 w-4" />
                            </Button>
                        </div>
                    </div>
                ))}

                <Button
                    type="button"
                    variant="outline"
                    onClick={() => headers.append({ key: "", value: "", description: "" })}
                    className="w-full"
                >
                    <Plus className="mr-2 h-4 w-4" />
                    Add Header
                </Button>
            </CardContent>
        </Card>
    )
}
