import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsDerived } from '@/components/hooks/useAnalyticsDerived/useAnalyticsDerived';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import { useAnalyticsOverview } from '@/components/providers/analyticsProvider/analyticsContext';
import { useEffect, useState } from 'react';
import {
    indexingHealthChipColor,
    indexingHealthLabelKey,
} from '@/components/analytics/indexingHealthStatus';

export const useAnalyticsScreenState = () => {
    const { t } = useI18n();
    const { formatBytes, formatPercent, formatDate } = useAnalyticsFormatters();
    const { period, duplicatesType, setPeriod, data, loading, error, refresh } = useAnalyticsOverview();
    const { usedPercent, reclaimablePercent } = useAnalyticsDerived(data);
    const [now, setNow] = useState(() => Date.now());

    useEffect(() => {
        const timer = window.setInterval(() => setNow(Date.now()), 60000);
        return () => window.clearInterval(timer);
    }, []);

    const updatedMinutes = (() => {
        if (!data?.generated_at) {
            return '-';
        }

        const generatedTime = new Date(data.generated_at).getTime();
        if (Number.isNaN(generatedTime)) {
            return '-';
        }

        const minutes = Math.max(0, Math.floor((now - generatedTime) / 60000));
        return String(minutes);
    })();

    const healthStatusLabel = t(indexingHealthLabelKey(data?.health.status));
    const healthStatusColor = indexingHealthChipColor(data?.health.status);

    return {
        t,
        period,
        duplicatesType,
        setPeriod,
        data,
        loading,
        error,
        refresh,
        formatBytes,
        formatPercent,
        formatDate,
        usedPercent,
        reclaimablePercent,
        updatedMinutes,
        healthStatusLabel,
        healthStatusColor,
        processingFailureTotal:
            (data?.processing.metadata_failed ?? 0) + (data?.processing.thumbnail_failed ?? 0),
    };
};

export type AnalyticsScreenState = ReturnType<typeof useAnalyticsScreenState>;
