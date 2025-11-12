"use client"

import { UseFormReturn, UseFieldArrayReturn } from "react-hook-form"
import { FormField, FormItem, FormLabel, FormControl, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Plus, Trash2 } from "lucide-react"
import { ApiMethodFormValues } from "./types"

type ParametersTabProps = {
    form: UseFormReturn<ApiMethodFormValues>
    queryParams: UseFieldArrayReturn<ApiMethodFormValues, "query_parameters">
    pathParams: UseFieldArrayReturn<ApiMethodFormValues, "path_parameters">
}

export function ParametersTab({ form, queryParams, pathParams }: ParametersTabProps) {
    return (
        <div className="space-y-3">
            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">Query Parameters</CardTitle>
                    <CardDescription className="text-xs">Parameters sent in the URL query string</CardDescription>
                </CardHeader>
                <CardContent className="space-y-3">
                    {queryParams.fields.map((field, index) => (
                        <div key={field.id} className="grid grid-cols-12 gap-2 items-start p-3 border rounded-lg">
                            <FormField
                                control={form.control}
                                name={`query_parameters.${index}.name`}
                                render={({ field }) => (
                                    <FormItem className="col-span-3">
                                        <FormLabel className="text-xs">Name</FormLabel>
                                        <FormControl>
                                            <Input placeholder="page" className="h-8 text-sm" {...field} />
                                        </FormControl>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />

                            <FormField
                                control={form.control}
                                name={`query_parameters.${index}.type`}
                                render={({ field }) => (
                                    <FormItem className="col-span-2">
                                        <FormLabel>Type</FormLabel>
                                        <Select onValueChange={field.onChange} defaultValue={field.value}>
                                            <FormControl>
                                                <SelectTrigger>
                                                    <SelectValue />
                                                </SelectTrigger>
                                            </FormControl>
                                            <SelectContent>
                                                <SelectItem value="string">String</SelectItem>
                                                <SelectItem value="number">Number</SelectItem>
                                                <SelectItem value="boolean">Boolean</SelectItem>
                                                <SelectItem value="object">Object</SelectItem>
                                                <SelectItem value="array">Array</SelectItem>
                                            </SelectContent>
                                        </Select>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />

                            <FormField
                                control={form.control}
                                name={`query_parameters.${index}.description`}
                                render={({ field }) => (
                                    <FormItem className="col-span-5">
                                        <FormLabel>Description</FormLabel>
                                        <FormControl>
                                            <Input placeholder="Page number" {...field} />
                                        </FormControl>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />

                            <FormField
                                control={form.control}
                                name={`query_parameters.${index}.required`}
                                render={({ field }) => (
                                    <FormItem className="col-span-1 flex items-center gap-2 pt-8">
                                        <FormControl>
                                            <input
                                                type="checkbox"
                                                checked={field.value}
                                                onChange={field.onChange}
                                                className="h-4 w-4"
                                            />
                                        </FormControl>
                                        <FormLabel className="!mt-0">Required</FormLabel>
                                    </FormItem>
                                )}
                            />

                            <div className="col-span-1 pt-8">
                                <Button
                                    type="button"
                                    variant="destructive"
                                    size="icon"
                                    onClick={() => queryParams.remove(index)}
                                >
                                    <Trash2 className="h-4 w-4" />
                                </Button>
                            </div>
                        </div>
                    ))}

                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => queryParams.append({ name: "", type: "string", required: false, description: "" })}
                        className="w-full"
                    >
                        <Plus className="mr-2 h-4 w-4" />
                        Add Query Parameter
                    </Button>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle className="text-lg">Path Parameters</CardTitle>
                    <CardDescription>Parameters embedded in the URL path</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    {pathParams.fields.map((field, index) => (
                        <div key={field.id} className="grid grid-cols-12 gap-3 items-start p-4 border rounded-lg">
                            <FormField
                                control={form.control}
                                name={`path_parameters.${index}.name`}
                                render={({ field }) => (
                                    <FormItem className="col-span-3">
                                        <FormLabel>Name</FormLabel>
                                        <FormControl>
                                            <Input placeholder="id" {...field} />
                                        </FormControl>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />

                            <FormField
                                control={form.control}
                                name={`path_parameters.${index}.type`}
                                render={({ field }) => (
                                    <FormItem className="col-span-2">
                                        <FormLabel>Type</FormLabel>
                                        <Select onValueChange={field.onChange} defaultValue={field.value}>
                                            <FormControl>
                                                <SelectTrigger>
                                                    <SelectValue />
                                                </SelectTrigger>
                                            </FormControl>
                                            <SelectContent>
                                                <SelectItem value="string">String</SelectItem>
                                                <SelectItem value="number">Number</SelectItem>
                                                <SelectItem value="boolean">Boolean</SelectItem>
                                            </SelectContent>
                                        </Select>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />

                            <FormField
                                control={form.control}
                                name={`path_parameters.${index}.description`}
                                render={({ field }) => (
                                    <FormItem className="col-span-6">
                                        <FormLabel>Description</FormLabel>
                                        <FormControl>
                                            <Input placeholder="User ID" {...field} />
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
                                    onClick={() => pathParams.remove(index)}
                                >
                                    <Trash2 className="h-4 w-4" />
                                </Button>
                            </div>
                        </div>
                    ))}

                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => pathParams.append({ name: "", type: "string", required: true, description: "" })}
                        className="w-full"
                    >
                        <Plus className="mr-2 h-4 w-4" />
                        Add Path Parameter
                    </Button>
                </CardContent>
            </Card>
        </div>
    )
}
