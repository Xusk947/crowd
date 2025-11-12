"use client"

import { UseFormReturn } from "react-hook-form"
import { useTranslations } from "next-intl"
import { FormField, FormItem, FormLabel, FormControl, FormDescription, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

type ApiAuthenticationProps = {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    form: UseFormReturn<any>
}

export function ApiAuthentication({ form }: ApiAuthenticationProps) {
    const t = useTranslations("ApiAuthentication")
    const authType = form.watch("auth_type")

    return (
        <Card>
            <CardHeader>
                <CardTitle>{t("title")}</CardTitle>
                <CardDescription>
                    {t("description")}
                </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                <FormField
                    control={form.control}
                    name="auth_type"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>{t("authTypeLabel")}</FormLabel>
                            <Select onValueChange={field.onChange} defaultValue={field.value}>
                                <FormControl>
                                    <SelectTrigger>
                                        <SelectValue placeholder={t("authTypePlaceholder")} />
                                    </SelectTrigger>
                                </FormControl>
                                <SelectContent>
                                    <SelectItem value="none">{t("authTypeNone")}</SelectItem>
                                    <SelectItem value="bearer">{t("authTypeBearer")}</SelectItem>
                                    <SelectItem value="basic">{t("authTypeBasic")}</SelectItem>
                                    <SelectItem value="api_key">{t("authTypeApiKey")}</SelectItem>
                                    <SelectItem value="oauth2">{t("authTypeOAuth2")}</SelectItem>
                                </SelectContent>
                            </Select>
                            <FormDescription>
                                {t("authTypeDescription")}
                            </FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />

                {authType !== "none" && (
                    <>
                        {authType === "api_key" && (
                            <FormField
                                control={form.control}
                                name="auth_header_name"
                                render={({ field }) => (
                                    <FormItem>
                                        <FormLabel>{t("headerNameLabel")}</FormLabel>
                                        <FormControl>
                                            <Input placeholder={t("headerNamePlaceholder")} {...field} />
                                        </FormControl>
                                        <FormDescription>
                                            {t("headerNameDescription")}
                                        </FormDescription>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />
                        )}

                        <FormField
                            control={form.control}
                            name="auth_value"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>
                                        {authType === "bearer" && t("tokenLabel")}
                                        {authType === "basic" && t("credentialsLabel")}
                                        {authType === "api_key" && t("apiKeyLabel")}
                                        {authType === "oauth2" && t("oauthTokenLabel")}
                                    </FormLabel>
                                    <FormControl>
                                        <Input 
                                            type="password"
                                            placeholder={t("authValuePlaceholder")} 
                                            {...field} 
                                        />
                                    </FormControl>
                                    <FormDescription>
                                        {t("authValueDescription")}
                                    </FormDescription>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />
                    </>
                )}
            </CardContent>
        </Card>
    )
}
