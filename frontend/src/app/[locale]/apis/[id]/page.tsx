import { getAPIById, checkApiOwnership } from "@/app/_api/apis"
import { notFound } from "next/navigation"
import ApiDetailView from "./_components/api-detail-view";

type PageProps = {
    params: Promise<{ id: string; locale: string }>
}

export default async function APIDetailPage({ params }: PageProps) {
    const { id, locale } = await params
    
    const result = await getAPIById(id)
    
    if (result.error || !result.data) {
        notFound()
    }
    
    const ownershipResult = await checkApiOwnership(id)
    const isOwner = ownershipResult.data?.is_owner || false
    
    return (
        <div className="container max-w-5xl mx-auto py-8 px-4">
            <ApiDetailView api={result.data} isOwner={isOwner} locale={locale} />
        </div>
    )
}
