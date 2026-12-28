import { useEffect, useRef, useState } from 'react';
import type { ImageDateGroup } from './imageDateGroups';

const READING_LINE_RATIO = 0.3;

const findMonthKeyAtReadingLine = (gallery: HTMLElement): string | null => {
    const readingLine = window.innerHeight * READING_LINE_RATIO;
    const sections = [...gallery.querySelectorAll<HTMLElement>('[data-month-key]')];
    const startedSections = sections.filter(
        (section) => section.getBoundingClientRect().top <= readingLine
    );
    const currentSection = startedSections[startedSections.length - 1] ?? sections[0];
    return currentSection?.dataset.monthKey ?? null;
};

/** Tells which month of the gallery is being looked at while the page scrolls. */
export const useVisibleMonthKey = (groups: ImageDateGroup[]) => {
    const galleryRef = useRef<HTMLDivElement>(null);
    const [visibleMonthKey, setVisibleMonthKey] = useState<string | null>(null);

    useEffect(() => {
        let pendingFrame = 0;
        const updateVisibleMonth = () => {
            pendingFrame = 0;
            const gallery = galleryRef.current;
            setVisibleMonthKey(gallery ? findMonthKeyAtReadingLine(gallery) : null);
        };
        const scheduleUpdate = () => {
            if (pendingFrame === 0) {
                pendingFrame = requestAnimationFrame(updateVisibleMonth);
            }
        };

        scheduleUpdate();
        window.addEventListener('scroll', scheduleUpdate, { capture: true, passive: true });
        return () => {
            window.removeEventListener('scroll', scheduleUpdate, { capture: true });
            cancelAnimationFrame(pendingFrame);
        };
    }, [groups]);

    return { galleryRef, visibleMonthKey };
};
