'use client';

import { Loader2 } from 'lucide-react';
import { useTranslations } from 'next-intl';

interface LoadingIndicatorProps {
    hasMore: boolean;
    apisCount: number;
    searchQuery: string;
}

export function LoadingIndicator({ hasMore, apisCount, searchQuery }: LoadingIndicatorProps) {
    const t = useTranslations('ApiList');

    if (!hasMore && apisCount > 0 && !searchQuery) {
        return (
            <div className="text-muted-foreground text-sm">
                {t('noMoreApis')}
            </div>
        );
    }

    return (
        <div className="flex items-center gap-2 text-muted-foreground">
            <Loader2 className="h-5 w-5 animate-spin" />
            <span>{t('loading')}</span>
        </div>
    );
}
