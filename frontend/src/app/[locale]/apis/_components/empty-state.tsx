'use client';

import { Globe } from 'lucide-react';
import { useTranslations } from 'next-intl';

interface EmptyStateProps {
    type: 'no-apis' | 'no-results';
}

export function EmptyState({ type }: EmptyStateProps) {
    const t = useTranslations('ApiList');

    if (type === 'no-results') {
        return (
            <div className="text-center py-12 text-muted-foreground">
                {t('noResults')}
            </div>
        );
    }

    return (
        <div className="flex flex-col items-center justify-center py-20 text-center">
            <div className="rounded-full bg-muted p-6 mb-4">
                <Globe className="h-12 w-12 text-muted-foreground" />
            </div>
            <h3 className="text-xl font-semibold mb-2">{t('noApis')}</h3>
            <p className="text-muted-foreground max-w-md">{t('noApisDescription')}</p>
        </div>
    );
}
