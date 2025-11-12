"use client"

import { UseFormReturn } from "react-hook-form"
import { useTranslations } from "next-intl"
import { FormField, FormItem, FormLabel, FormControl, FormDescription, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { TagsInputField } from "@/components/ui/tags-input"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

type ApiBasicInfoProps = {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    form: UseFormReturn<any>
}

export function ApiBasicInfo({ form }: ApiBasicInfoProps) {
    const t = useTranslations("ApiBasicInfo")
    
    return (
        <Card>
            <CardHeader>
                <CardTitle>{t("title")}</CardTitle>
                <CardDescription>
                    {t("description")}
                </CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
                <FormField
                    control={form.control}
                    name="name"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>{t("nameLabel")}</FormLabel>
                            <FormControl>
                                <Input placeholder={t("namePlaceholder")} {...field} />
                            </FormControl>
                            <FormDescription>{t("nameDescription")}</FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />

                <FormField
                    control={form.control}
                    name="base_url"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>{t("baseUrlLabel")}</FormLabel>
                            <FormControl>
                                <Input placeholder={t("baseUrlPlaceholder")} {...field} />
                            </FormControl>
                            <FormDescription>{t("baseUrlDescription")}</FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />

                <FormField
                    control={form.control}
                    name="description"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>{t("descriptionLabel")}</FormLabel>
                            <FormControl>
                                <Textarea
                                    placeholder={t("descriptionPlaceholder")}
                                    className="resize-none"
                                    {...field}
                                />
                            </FormControl>
                            <FormDescription>{t("descriptionDescription")}</FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />

                <FormField
                    control={form.control}
                    name="documentation_url"
                    render={({ field }) => (
                        <FormItem>
                            <FormLabel>{t("documentationUrlLabel")}</FormLabel>
                            <FormControl>
                                <Input placeholder={t("documentationUrlPlaceholder")} {...field} />
                            </FormControl>
                            <FormDescription>{t("documentationUrlDescription")}</FormDescription>
                            <FormMessage />
                        </FormItem>
                    )}
                />

                <TagsInputField
                    name="tags"
                    label={t("tagsLabel")}
                    placeholder={t("tagsPlaceholder")}
                    description={t("tagsDescription")}
                    maxTags={5}
                />
            </CardContent>
        </Card>
    )
}
