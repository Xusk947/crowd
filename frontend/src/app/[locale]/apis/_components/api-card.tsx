'use client';

import { API } from '@/app/_api/apis';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { ExternalLink, Globe, Calendar, User } from 'lucide-react';
import { useTranslations } from 'next-intl';
import Link from 'next/link';

interface ApiCardProps {
    api: API;
    locale: string;
}

export function ApiCard({ api, locale }: ApiCardProps) {
    const t = useTranslations('ApiList');

    return (
        <Link href={`/${locale}/apis/${api.id}`}>
            <Card className="h-full hover:shadow-xl transition-all duration-300 hover:-translate-y-1 cursor-pointer group border-2 hover:border-primary/50">
                <CardHeader className="space-y-3">
                    <div className="flex items-start justify-between gap-2">
                        <CardTitle className="text-xl group-hover:text-primary transition-colors line-clamp-1">
                            {api.name}
                        </CardTitle>
                        {api.documentation_url && (
                            <a
                                href={api.documentation_url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="text-muted-foreground hover:text-primary transition-colors"
                                onClick={(e) => e.stopPropagation()}
                            >
                                <ExternalLink className="h-4 w-4" />
                            </a>
                        )}
                    </div>
                    <CardDescription className="line-clamp-2 min-h-[2.5rem]">
                        {api.description || t('noDescription')}
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="space-y-2">
                        <div className="flex items-center gap-2 text-sm text-muted-foreground">
                            <Globe className="h-4 w-4 flex-shrink-0" />
                            <code className="bg-muted px-2 py-1 rounded text-xs truncate flex-1">
                                {api.base_url}
                            </code>
                        </div>
                        
                        <div className="flex items-center gap-2 text-sm text-muted-foreground">
                            <User className="h-4 w-4 flex-shrink-0" />
                            <span className="truncate text-xs">
                                {api.owner_wallet_id.slice(0, 8)}...{api.owner_wallet_id.slice(-6)}
                            </span>
                        </div>
                        
                        <div className="flex items-center gap-2 text-sm text-muted-foreground">
                            <Calendar className="h-4 w-4 flex-shrink-0" />
                            <span className="text-xs">
                                {new Date(api.created_at).toLocaleDateString()}
                            </span>
                        </div>
                    </div>
                    
                    {api.tags && api.tags.length > 0 && (
                        <div className="flex flex-wrap gap-1.5 pt-2 border-t">
                            {api.tags.slice(0, 3).map((tag, index) => (
                                <Badge key={index} variant="secondary" className="text-xs">
                                    {tag}
                                </Badge>
                            ))}
                            {api.tags.length > 3 && (
                                <Badge variant="outline" className="text-xs">
                                    +{api.tags.length - 3}
                                </Badge>
                            )}
                        </div>
                    )}
                </CardContent>
            </Card>
        </Link>
    );
}
