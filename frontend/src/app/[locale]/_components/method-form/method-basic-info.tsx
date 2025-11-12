"use client"

import { UseFormReturn } from "react-hook-form"
import { FormField, FormItem, FormLabel, FormControl, FormDescription, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Badge } from "@/components/ui/badge"
import { ApiMethodFormValues } from "./types"
import { cn } from "@/lib/utils"

const HTTP_METHODS = [
    { value: "GET", color: "bg-blue-500" },
    { value: "POST", color: "bg-green-500" },
    { value: "PUT", color: "bg-yellow-500" },
    { value: "DELETE", color: "bg-red-500" },
    { value: "PATCH", color: "bg-purple-500" },
    { value: "HEAD", color: "bg-gray-500" },
    { value: "OPTIONS", color: "bg-orange-500" },
] as const

type MethodBasicInfoProps = {
    form: UseFormReturn<ApiMethodFormValues>
}

export function MethodBasicInfo({ form }: MethodBasicInfoProps) {
    const selectedMethod = form.watch("method")

    return (
        <div className="space-y-4">
            <FormField
                control={form.control}
                name="method"
                render={({ field }) => (
                    <FormItem className="hidden">
                        <FormControl>
                            <Select onValueChange={field.onChange} defaultValue={field.value}>
                                <SelectContent>
                                    {HTTP_METHODS.map((method) => (
                                        <SelectItem key={method.value} value={method.value}>
                                            {method.value}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </FormControl>
                    </FormItem>
                )}
            />

            <FormField
                control={form.control}
                name="endpoint"
                render={({ field }) => (
                    <FormItem>
                        <FormLabel className="text-sm">Endpoint</FormLabel>
                        <FormControl>
                            <div className="flex items-center gap-2">
                                <Select onValueChange={(value) => {
                                    form.setValue("method", value as "GET" | "POST" | "PUT" | "DELETE" | "PATCH" | "HEAD" | "OPTIONS");
                                }} value={selectedMethod}>
                                    <FormControl>
                                        <SelectTrigger className={
                                            cn(
                                                "h-9",
                                                HTTP_METHODS.find(m => m.value === selectedMethod)?.color,
                                            )
                                        }>
                                            <SelectValue>
                                                <p
                                                    className={cn(
                                                        "text-white font-medium px-2 py-1 border-0"
                                                    )}
                                                >
                                                    {selectedMethod}
                                                </p>
                                            </SelectValue>
                                        </SelectTrigger>
                                    </FormControl>
                                    <SelectContent>
                                        {HTTP_METHODS.map((method) => (
                                            <SelectItem key={method.value} value={method.value}>
                                                <Badge
                                                    className={method.color + " text-white font-medium px-2 py-1 border-0"}
                                                >
                                                    {method.value}
                                                </Badge>
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                                <Input
                                    placeholder="/users/{id}"
                                    className="h-9 font-mono flex-1"
                                    {...field}
                                />
                            </div>
                        </FormControl>
                        <FormDescription className="text-xs">Use {"{param}"} for path parameters</FormDescription>
                        <FormMessage />
                    </FormItem>
                )}
            />

            <FormField
                control={form.control}
                name="summary"
                render={({ field }) => (
                    <FormItem>
                        <FormLabel className="text-sm">Summary</FormLabel>
                        <FormControl>
                            <Input placeholder="Get user by ID" className="h-9" {...field} />
                        </FormControl>
                        <FormMessage />
                    </FormItem>
                )}
            />

            <FormField
                control={form.control}
                name="description"
                render={({ field }) => (
                    <FormItem>
                        <FormLabel className="text-sm">Description (Optional)</FormLabel>
                        <FormControl>
                            <Textarea
                                placeholder="Detailed description..."
                                className="resize-none min-h-[60px] text-sm"
                                {...field}
                            />
                        </FormControl>
                        <FormMessage />
                    </FormItem>
                )}
            />

            <FormField
                control={form.control}
                name="call_price"
                render={({ field }) => {
                    const price = parseFloat(field.value || "0");
                    const earnings = {
                        "100": (price * 100).toFixed(6),
                        "1k": (price * 1000).toFixed(6),
                        "10k": (price * 10000).toFixed(6),
                        "100k": (price * 100000).toFixed(6)
                    };

                    return (
                        <FormItem>
                            <FormLabel className="text-sm">Call Price (SOL)</FormLabel>
                            <FormControl>
                                <Input
                                    type="number"
                                    step="0.000001"
                                    placeholder="0.001"
                                    className="h-9"
                                    {...field}
                                />
                            </FormControl>
                            {price > 0 && (
                                <FormDescription className="text-xs text-muted-foreground">
                                    <ul>
                                        <li>~{earnings["100"]} SOL (100 req)</li>
                                        <li>~{earnings["1k"]} SOL (1k req)</li>
                                        <li>~{earnings["10k"]} SOL (10k req)</li>
                                        <li>~{earnings["100k"]} SOL (100k req)</li>
                                    </ul>
                                </FormDescription>
                            )}
                            <FormMessage />
                        </FormItem>
                    );
                }}
            />
        </div>
    )
}
