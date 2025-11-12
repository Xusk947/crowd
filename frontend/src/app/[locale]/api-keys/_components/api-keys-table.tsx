"use client"

import { useTranslations } from "next-intl"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Trash2 } from "lucide-react"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { ApiKey } from "@/app/_api/api-keys"

type ApiKeysTableProps = {
  apiKeys: ApiKey[]
  onDelete: (id: string) => void
}

export function ApiKeysTable({ apiKeys, onDelete }: ApiKeysTableProps) {
  const t = useTranslations("ApiKeys")

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString()
  }

  const handleDelete = (id: string) => {
    if (confirm(t("deleteConfirm"))) {
      onDelete(id)
    }
  }

  return (
    <div className="rounded-lg border bg-card">
      <Table>
        <TableHeader>
          <TableRow className="hover:bg-transparent">
            <TableHead className="font-semibold">{t("keyName")}</TableHead>
            <TableHead className="w-[120px] font-semibold">Status</TableHead>
            <TableHead className="font-semibold">{t("created")}</TableHead>
            <TableHead className="font-semibold">{t("lastUsed")}</TableHead>
            <TableHead className="w-[80px]"></TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {apiKeys.map((key) => (
            <TableRow key={key.id} className="group">
              <TableCell className="font-medium">
                <div className="flex items-center gap-2">
                  <div className="h-2 w-2 rounded-full bg-primary/20" />
                  {key.name}
                </div>
              </TableCell>
              <TableCell>
                <Badge 
                  variant={key.is_active ? "default" : "secondary"} 
                  className="font-medium"
                >
                  {key.is_active ? t("active") : t("inactive")}
                </Badge>
              </TableCell>
              <TableCell className="text-sm text-muted-foreground">
                {formatDate(key.created_at)}
              </TableCell>
              <TableCell className="text-sm">
                {key.last_used ? (
                  <span className="text-muted-foreground">{formatDate(key.last_used)}</span>
                ) : (
                  <span className="inline-flex items-center gap-1.5 text-amber-600 dark:text-amber-500">
                    <span className="h-1.5 w-1.5 rounded-full bg-amber-600 dark:bg-amber-500" />
                    {t("neverUsed")}
                  </span>
                )}
              </TableCell>
              <TableCell>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => handleDelete(key.id)}
                  className="h-8 w-8 p-0 opacity-0 transition-opacity group-hover:opacity-100 hover:bg-destructive/10 hover:text-destructive"
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
