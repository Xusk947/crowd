'use client';

import { useEffect, useRef } from 'react';

interface UseIntersectionObserverProps {
    onIntersect: () => void;
    enabled: boolean;
}

export function useIntersectionObserver({ onIntersect, enabled }: UseIntersectionObserverProps) {
    const targetRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!enabled) return;

        const observer = new IntersectionObserver(
            entries => {
                if (entries[0].isIntersecting) {
                    onIntersect();
                }
            },
            { threshold: 0.1 }
        );

        const currentTarget = targetRef.current;
        if (currentTarget) {
            observer.observe(currentTarget);
        }

        return () => {
            if (currentTarget) {
                observer.unobserve(currentTarget);
            }
        };
    }, [onIntersect, enabled]);

    return targetRef;
}
