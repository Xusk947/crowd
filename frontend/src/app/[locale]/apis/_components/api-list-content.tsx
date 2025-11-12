'use client';

import { useEffect, useState, useCallback, useRef } from 'react';
import { useParams } from 'next/navigation';
import { useApiList } from '../_hooks/use-api-list';
import { useDebounce } from '../_hooks/use-debounce';
import { useIntersectionObserver } from '../_hooks/use-intersection-observer';
import { ApiCard } from './api-card';
import { SearchBar } from './search-bar';
import { EmptyState } from './empty-state';
import { LoadingIndicator } from './loading-indicator';

export default function ApiListContent() {
    const params = useParams();
    const locale = params.locale as string;
    const [searchQuery, setSearchQuery] = useState('');
    const debouncedQuery = useDebounce(searchQuery, 500);
    const isInitialMount = useRef(true);
    
    const { apis, loading, hasMore, loadApis, resetAndSearch } = useApiList();

    const handleLoadMore = useCallback(() => {
        if (!loading && hasMore) {
            loadApis(debouncedQuery);
        }
    }, [loading, hasMore, debouncedQuery, loadApis]);

    const observerTarget = useIntersectionObserver({
        onIntersect: handleLoadMore,
        enabled: hasMore && !loading,
    });

    useEffect(() => {
        loadApis('');
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(() => {
        const trimmedQuery = debouncedQuery.trim();
        
        if (isInitialMount.current) {
            isInitialMount.current = false;
            return;
        }
        
        if (trimmedQuery.length > 0 && trimmedQuery.length < 3) {
            return;
        }
        
        resetAndSearch(debouncedQuery);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [debouncedQuery]);

    return (
        <div className="space-y-6">
            <SearchBar value={searchQuery} onChange={setSearchQuery} />

            {loading && apis.length === 0 ? (
                <div className="flex items-center justify-center py-20">
                    <LoadingIndicator 
                        hasMore={hasMore} 
                        apisCount={apis.length} 
                        searchQuery={searchQuery}
                    />
                </div>
            ) : apis.length === 0 && !loading && !searchQuery ? (
                <EmptyState type="no-apis" />
            ) : apis.length === 0 && searchQuery && !loading ? (
                <EmptyState type="no-results" />
            ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                    {apis.map((api) => (
                        <ApiCard key={api.id} api={api} locale={locale} />
                    ))}
                </div>
            )}

            <div ref={observerTarget} className="py-8 flex justify-center">
                {loading && apis.length > 0 && (
                    <LoadingIndicator 
                        hasMore={hasMore} 
                        apisCount={apis.length} 
                        searchQuery={searchQuery}
                    />
                )}
                {!loading && !hasMore && apis.length > 0 && !searchQuery && (
                    <LoadingIndicator 
                        hasMore={hasMore} 
                        apisCount={apis.length} 
                        searchQuery={searchQuery}
                    />
                )}
            </div>
        </div>
    );
}
