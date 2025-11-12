import { Suspense } from 'react';
import ApiListContent from './_components/api-list-content';
import { getTranslations } from 'next-intl/server';
import { Loader2 } from 'lucide-react';

export default async function ApisPage() {
    const t = await getTranslations('ApiList');
    
    return (
        <div className="container max-w-7xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
            <div className="mb-8 space-y-2">
                <h1 className="text-4xl md:text-5xl font-bold tracking-tight bg-gradient-to-r from-primary to-primary/60 bg-clip-text text-transparent">
                    {t('title')}
                </h1>
                <p className="text-muted-foreground text-lg">
                    {t('subtitle')}
                </p>
            </div>
            
            <Suspense fallback={
                <div className="flex items-center justify-center py-20">
                    <div className="flex items-center gap-3">
                        <Loader2 className="h-6 w-6 animate-spin text-primary" />
                        <span className="text-muted-foreground">{t('loading')}</span>
                    </div>
                </div>
            }>
                <ApiListContent />
            </Suspense>
        </div>
    );
}
