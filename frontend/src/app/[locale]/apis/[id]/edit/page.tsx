import { notFound, redirect } from "next/navigation"
import { getTranslations } from "next-intl/server"
import EditApiForm from "../_components/edit-api-form"
import { checkApiOwnership } from "@/app/_api/apis"
import { getAPIById } from "@/app/_api/apis"

type PageProps = {
    params: Promise<{ id: string; locale: string }>
}

export default async function EditAPIPage({ params }: PageProps) {
    const { id, locale } = await params
    const t = await getTranslations("EditApiPage")
    
    const ownershipResult = await checkApiOwnership(id)
    
    if (ownershipResult.error || !ownershipResult.data?.is_owner) {
        redirect(`/${locale}/apis`)
    }
    
    const result = await getAPIById(id)
    
    if (result.error || !result.data) {
        notFound()
    }
    
    return (
        <div className="container max-w-5xl mx-auto py-8 px-4">
            <div className="mb-8">
                <h1 className="text-3xl font-bold mb-2">{t("title")}</h1>
                <p className="text-muted-foreground">
                    {t("description")}
                </p>
            </div>
            
            <EditApiForm api={result.data} />
        </div>
    )
}
