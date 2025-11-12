"use client"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { SwaggerMethod } from "@/lib/swagger-parser"

type MethodListItemProps = {
    method: SwaggerMethod
    index: number
    onEdit: (index: number) => void
    onDelete: (index: number) => void
    onPriceChange: (index: number, price: string) => void
}

export function MethodListItem({ method, index, onEdit, onDelete, onPriceChange }: MethodListItemProps) {
    const getMethodColor = () => {
        switch (method.method) {
            case 'GET': return 'bg-blue-500'
            case 'POST': return 'bg-green-500'
            case 'PUT': return 'bg-yellow-500'
            case 'DELETE': return 'bg-red-500'
            default: return 'bg-purple-500'
        }
    }

    return (
        <div className="flex items-center gap-3 p-3 border rounded-lg hover:bg-gray-50">
            <Badge className={getMethodColor()}>
                {method.method}
            </Badge>
            <code className="text-sm flex-1 font-mono">{method.endpoint}</code>
            <span className="text-sm text-gray-600 truncate max-w-[150px]">
                {method.summary}
            </span>
            <div className="flex items-center gap-2">
                <div className="flex items-center gap-1">
                    <Input
                        type="number"
                        step="0.000001"
                        placeholder="0.001"
                        value={method.call_price || '0'}
                        onChange={(e) => onPriceChange(index, e.target.value)}
                        className="w-24 h-8 text-xs"
                    />
                    <span className="text-xs text-gray-500">SOL</span>
                </div>
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => onEdit(index)}
                >
                    Edit
                </Button>
                <Button
                    type="button"
                    variant="destructive"
                    size="sm"
                    onClick={() => onDelete(index)}
                >
                    Delete
                </Button>
            </div>
        </div>
    )
}
