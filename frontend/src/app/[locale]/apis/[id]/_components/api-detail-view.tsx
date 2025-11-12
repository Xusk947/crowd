'use client';

import { API } from '@/app/_api/apis';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ExternalLink, Edit, Lock } from 'lucide-react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { MethodTester } from './method-tester';

type ApiDetailViewProps = {
    api: API;
    isOwner: boolean;
    locale: string;
};

export default function ApiDetailView({ api, isOwner, locale }: ApiDetailViewProps) {
    const t = useTranslations('ApiDetail');

    return (
        <>
            <div className="mb-8 flex items-start justify-between">
                <div>
                    <h1 className="text-4xl font-bold mb-2">{api.name}</h1>
                    <p className="text-muted-foreground text-lg">
                        {api.description}
                    </p>
                </div>
                {isOwner && (
                    <Link href={`/${locale}/apis/${api.id}/edit`}>
                        <Button>
                            <Edit className="h-4 w-4 mr-2" />
                            {t('editButton')}
                        </Button>
                    </Link>
                )}
            </div>

            <div className="space-y-6">
                <Card>
                    <CardHeader>
                        <CardTitle>{t('basicInfo')}</CardTitle>
                    </CardHeader>
                    <CardContent className="space-y-4">
                        <div>
                            <label className="text-sm font-semibold text-muted-foreground">
                                {t('baseUrl')}
                            </label>
                            <div className="mt-1">
                                <code className="bg-muted px-3 py-2 rounded text-sm block">
                                    {api.base_url}
                                </code>
                            </div>
                        </div>

                        {api.documentation_url && (
                            <div>
                                <label className="text-sm font-semibold text-muted-foreground">
                                    {t('documentation')}
                                </label>
                                <div className="mt-1">
                                    <a
                                        href={api.documentation_url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        className="text-primary hover:underline flex items-center gap-1"
                                    >
                                        {api.documentation_url}
                                        <ExternalLink className="h-3 w-3" />
                                    </a>
                                </div>
                            </div>
                        )}

                        <div>
                            <label className="text-sm font-semibold text-muted-foreground">
                                {t('owner')}
                            </label>
                            <div className="mt-1 flex items-center gap-2">
                                <code className="text-sm">
                                    {api.owner_wallet_id.slice(0, 8)}...{api.owner_wallet_id.slice(-6)}
                                </code>
                                {isOwner && (
                                    <Badge variant="secondary" className="text-xs">
                                        {t('you')}
                                    </Badge>
                                )}
                            </div>
                        </div>

                        {api.tags && api.tags.length > 0 && (
                            <div>
                                <label className="text-sm font-semibold text-muted-foreground">
                                    {t('tags')}
                                </label>
                                <div className="mt-2 flex flex-wrap gap-2">
                                    {api.tags.map((tag, index) => (
                                        <Badge key={index} variant="outline">
                                            {tag}
                                        </Badge>
                                    ))}
                                </div>
                            </div>
                        )}

                        {api.auth_type && api.auth_type !== 'none' && (
                            <div>
                                <label className="text-sm font-semibold text-muted-foreground flex items-center gap-2">
                                    <Lock className="h-4 w-4" />
                                    {t('authentication')}
                                </label>
                                <div className="mt-1">
                                    <Badge variant="secondary">
                                        {api.auth_type.toUpperCase()}
                                    </Badge>
                                </div>
                            </div>
                        )}

                        <div className="pt-4 border-t text-xs text-muted-foreground">
                            <div className="flex justify-between">
                                <span>{t('created')}: {new Date(api.created_at).toLocaleString()}</span>
                                <span>{t('updated')}: {new Date(api.updated_at).toLocaleString()}</span>
                            </div>
                        </div>
                    </CardContent>
                </Card>

                {!isOwner && (
                    <Card className="border-amber-200 bg-amber-50 dark:bg-amber-950/20">
                        <CardContent className="pt-6">
                            <p className="text-sm text-amber-800 dark:text-amber-200">
                                {t('viewOnlyMessage')}
                            </p>
                        </CardContent>
                    </Card>
                )}

                {api.methods && api.methods.length > 0 && (
                    <div className="space-y-4">
                        <h2 className="text-2xl font-bold">{t('methods')}</h2>
                        <div className="space-y-3">
                            {api.methods.map((method) => (
                                <MethodTester
                                    key={method.id}
                                    method={method}
                                    ownerWalletId={api.owner_wallet_id}
                                />
                            ))}
                        </div>
                    </div>
                )}
            </div>
        </>
    );
}
