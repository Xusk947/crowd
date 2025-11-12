'use client';

import { useState, useCallback, useRef } from 'react';
import { API } from '@/app/_api/apis';
import { getAPIs } from '../_actions/get-apis';

const LIMIT = 12;

export function useApiList() {
    const [apis, setApis] = useState<API[]>([]);
    const [offset, setOffset] = useState(0);
    const [loading, setLoading] = useState(false);
    const [hasMore, setHasMore] = useState(true);
    const loadingRef = useRef(false);

    const loadApis = useCallback(async (query: string, isNewSearch = false) => {
        if (loadingRef.current || (!isNewSearch && !hasMore)) {
            return;
        }

        loadingRef.current = true;
        setLoading(true);
        
        const currentOffset = isNewSearch ? 0 : offset;
        const searchQuery = query.trim();
        const queryToSend = searchQuery.length >= 3 ? searchQuery : undefined;
        
        try {
            const result = await getAPIs(currentOffset, LIMIT, queryToSend);
            
            if (result.error || !result.data) {
                setHasMore(false);
                if (isNewSearch) {
                    setApis([]);
                }
                return;
            }

            if (result.data.length === 0) {
                setHasMore(false);
                if (isNewSearch) {
                    setApis([]);
                }
                return;
            }

            if (result.data.length < LIMIT) {
                setHasMore(false);
            } else {
                setHasMore(true);
            }

            if (isNewSearch) {
                setApis(result.data);
                setOffset(LIMIT);
            } else {
                setApis(prev => [...prev, ...result.data!]);
                setOffset(prev => prev + LIMIT);
            }
        } catch (error) {
            console.error('[useApiList] Failed to load APIs:', error);
            setHasMore(false);
        } finally {
            setLoading(false);
            loadingRef.current = false;
        }
    }, [offset, hasMore]);

    const resetAndSearch = useCallback((query: string) => {
        setHasMore(true);
        setOffset(0);
        loadApis(query, true);
    }, [loadApis]);

    return {
        apis,
        loading,
        hasMore,
        loadApis,
        resetAndSearch,
    };
}
