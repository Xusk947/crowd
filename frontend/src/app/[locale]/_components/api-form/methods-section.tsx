"use client"

import { useTranslations } from "next-intl"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { ScrollArea } from "@/components/ui/scroll-area"
import { Plus } from "lucide-react"
import { SwaggerMethod } from "@/lib/swagger-parser"
import { MethodListItem } from "./method-list-item"

type MethodsSectionProps = {
    methods: SwaggerMethod[]
    onAddMethod: () => void
    onEditMethod: (index: number) => void
    onDeleteMethod: (index: number) => void
    onPriceChange: (index: number, price: string) => void
}

export function MethodsSection({
    methods,
    onAddMethod,
    onEditMethod,
    onDeleteMethod,
    onPriceChange
}: MethodsSectionProps) {
    const t = useTranslations("MethodsSection")
    
    return (
        <Card>
            <CardHeader>
                <div className="flex items-center justify-between">
                    <div>
                        <CardTitle>{t("title", { count: methods.length })}</CardTitle>
                        <CardDescription>
                            {t("description")}
                        </CardDescription>
                    </div>
                    <Button type="button" onClick={onAddMethod}>
                        <Plus className="mr-2 h-4 w-4" />
                        {t("addManually")}
                    </Button>
                </div>
            </CardHeader>
            <CardContent>
                {methods.length === 0 ? (
                    <div className="text-center py-8 text-gray-500">
                        {t("noMethods")}
                    </div>
                ) : (
                    <ScrollArea className="h-[400px] w-full">
                        <div className="space-y-3">
                            {methods.map((method, idx) => (
                                <MethodListItem
                                    key={idx}
                                    method={method}
                                    index={idx}
                                    onEdit={onEditMethod}
                                    onDelete={onDeleteMethod}
                                    onPriceChange={onPriceChange}
                                />
                            ))}
                        </div>
                    </ScrollArea>
                )}
            </CardContent>
        </Card>
    )
}
