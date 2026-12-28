import { useEffect, useRef, useState } from 'react';
import { findScrollContainer } from '@/shared/scroll/findScrollContainer';

const NEAR_VIEWPORT_MARGIN = '800px';

/** Tells whether an element is on screen or about to scroll into it. */
export const useIsNearViewport = <ObservedElement extends HTMLElement>(
    isInitiallyNear: boolean
) => {
    const observedRef = useRef<ObservedElement>(null);
    const [isNear, setIsNear] = useState(
        isInitiallyNear || typeof IntersectionObserver === 'undefined'
    );

    useEffect(() => {
        const observedElement = observedRef.current;
        if (!observedElement || typeof IntersectionObserver === 'undefined') {
            return;
        }
        const observer = new IntersectionObserver(
            (entries) => {
                const latestEntry = entries[entries.length - 1];
                setIsNear(latestEntry?.isIntersecting ?? false);
            },
            {
                root: findScrollContainer(observedElement),
                rootMargin: `${NEAR_VIEWPORT_MARGIN} 0px`,
            }
        );
        observer.observe(observedElement);
        return () => observer.disconnect();
    }, []);

    return { observedRef, isNear };
};
