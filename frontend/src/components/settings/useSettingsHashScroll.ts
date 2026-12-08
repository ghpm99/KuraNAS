import { useEffect } from 'react';
import { useLocation } from 'react-router-dom';

export const scrollToSettingsSection = (sectionId: string) => {
    document.getElementById(sectionId)?.scrollIntoView?.({ behavior: 'smooth', block: 'start' });
};

export const useSettingsHashScroll = () => {
    const { hash } = useLocation();

    useEffect(() => {
        const anchorId = decodeURIComponent(hash.replace(/^#/, ''));
        if (anchorId === '') {
            return;
        }
        scrollToSettingsSection(anchorId);
    }, [hash]);
};
