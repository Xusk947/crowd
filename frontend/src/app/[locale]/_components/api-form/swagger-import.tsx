"use client"

import { useState, useEffect } from "react"
import { Input } from "@/components/ui/input"
import { Loader2, CheckCircle2 } from "lucide-react"

type SwaggerImportProps = {
    onImport: (url: string) => Promise<void>
    isParsing: boolean
}

const isValidUrl = (url: string): boolean => {
    try {
        const urlObj = new URL(url)
        return urlObj.protocol === 'http:' || urlObj.protocol === 'https:'
    } catch {
        return false
    }
}

export function SwaggerImport({ onImport, isParsing }: SwaggerImportProps) {
    const [swaggerUrl, setSwaggerUrl] = useState("")
    const [lastImportedUrl, setLastImportedUrl] = useState("")

    useEffect(() => {
        if (!swaggerUrl || isParsing || swaggerUrl === lastImportedUrl) {
            return
        }

        if (isValidUrl(swaggerUrl)) {
            const timer = setTimeout(async () => {
                setLastImportedUrl(swaggerUrl)
                await onImport(swaggerUrl)
            }, 800)

            return () => clearTimeout(timer)
        }
    }, [swaggerUrl, isParsing, lastImportedUrl, onImport])

    return (
        <div className="relative">
            <Input
                placeholder="https://api.example.com/swagger.json"
                value={swaggerUrl}
                onChange={(e) => setSwaggerUrl(e.target.value)}
                className="pr-10"
                disabled={isParsing}
            />
            {isParsing && (
                <div className="absolute right-3 top-1/2 -translate-y-1/2">
                    <Loader2 className="h-4 w-4 animate-spin text-gray-400" />
                </div>
            )}
            {!isParsing && lastImportedUrl && swaggerUrl === lastImportedUrl && (
                <div className="absolute right-3 top-1/2 -translate-y-1/2">
                    <CheckCircle2 className="h-4 w-4 text-green-500" />
                </div>
            )}
        </div>
    )
}
