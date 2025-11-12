"use client"

import { useTranslations } from "next-intl"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { SwaggerImport } from "./swagger-import"

type SwaggerImportSectionProps = {
    onImport: (url: string) => Promise<void>
    isParsing: boolean
}

export function SwaggerImportSection({ onImport, isParsing }: SwaggerImportSectionProps) {
    const t = useTranslations("SwaggerImportSection")
    
    return (
        <Card>
            <CardHeader>
                <CardTitle>{t("title")}</CardTitle>
                <CardDescription>
                    {t("description")}
                </CardDescription>
            </CardHeader>
            <CardContent>
                <SwaggerImport onImport={onImport} isParsing={isParsing} />
            </CardContent>
        </Card>
    )
}
