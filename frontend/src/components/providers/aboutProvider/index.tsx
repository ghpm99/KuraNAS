import { useQuery } from '@tanstack/react-query';
import { AboutContext, AboutContextType } from './AboutContext';
import { useEffect, useState } from 'react';
import { formatElapsedDuration } from '@/shared/utils/formatElapsedDuration';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getAboutConfiguration } from '@/service/configuration';
import { settingsStaleTimeMs } from '../queryFreshness';

const initialAboutContext: AboutContextType = {
    version: '',
    commit_hash: '',
    platform: '',
    enable_workers: false,
    gin_mode: '',
    lang: '',
    path: '',
    uptime: '',
    statup_time: new Date().toISOString(),
    gin_version: '',
    go_version: '',
    node_version: '',
};

export const AboutProvider = ({ children }: { children: React.ReactNode }) => {
    const [currentTime, setCurrentTime] = useState(new Date());
    const { t } = useI18n();

    useEffect(() => {
        const timer = setInterval(() => {
            setCurrentTime(new Date());
        }, 1000);

        return () => clearInterval(timer);
    }, []);

    const { data } = useQuery({
        queryKey: ['about'],
        queryFn: getAboutConfiguration,
        staleTime: settingsStaleTimeMs,
        refetchOnWindowFocus: false,
    });

    const getCurrentUptime = (): string => {
        const startedAtTimestamp = data?.startup_time || data?.statup_time;
        if (!startedAtTimestamp) {
            return t('LOADING');
        }
        const date = new Date(startedAtTimestamp);
        const uptimeInSeconds = Math.floor((currentTime.getTime() - date.getTime()) / 1000);
        return formatElapsedDuration(uptimeInSeconds);
    };

    const value = {
        ...(data || initialAboutContext),
        uptime: getCurrentUptime(),
    };

    return <AboutContext.Provider value={value}>{children}</AboutContext.Provider>;
};
