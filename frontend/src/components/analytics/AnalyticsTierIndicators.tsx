import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsKpiCard from '@/components/analytics/AnalyticsKpiCard';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsStorageBlock } from '@/components/analytics/useAnalyticsStorageBlock';
import styles from './AnalyticsScreen.module.css';

const AnalyticsTierIndicators = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const storageBlock = useAnalyticsStorageBlock();
    const tiers = storageBlock.data?.tiers;

    return (
        <AnalyticsSection
            title={t('ANALYTICS_TIERS_TITLE')}
            loading={storageBlock.status === 'pending'}
            errorKey={storageBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={storageBlock.errorMessage}
            onRetry={storageBlock.retry}
            empty={storageBlock.status === 'success' && !tiers}
        >
            {tiers ? (
                <div className={styles.grid}>
                    <div className={styles.span6}>
                        <AnalyticsKpiCard
                            title={t('ANALYTICS_TIER_HOT')}
                            value={formatBytes(tiers.hot_bytes)}
                        />
                    </div>
                    <div className={styles.span6}>
                        <AnalyticsKpiCard
                            title={t('ANALYTICS_TIER_COLD')}
                            value={formatBytes(tiers.cold_bytes)}
                        />
                    </div>
                </div>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsTierIndicators;
