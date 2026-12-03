import { getFilesRecentRoute } from '@/app/routes';
import Button from '@/components/ui/Button/Button';
import AnalyticsDuplicatesPreview from '@/components/analytics/AnalyticsDuplicatesPreview';
import AnalyticsDuplicatesSummary from '@/components/analytics/AnalyticsDuplicatesSummary';
import AnalyticsExtensionDistribution from '@/components/analytics/AnalyticsExtensionDistribution';
import AnalyticsIndexingHealth from '@/components/analytics/AnalyticsIndexingHealth';
import AnalyticsHotFolders from '@/components/analytics/AnalyticsHotFolders';
import AnalyticsLargestFiles from '@/components/analytics/AnalyticsLargestFiles';
import AnalyticsKpiCard from '@/components/analytics/AnalyticsKpiCard';
import AnalyticsStorageIndicators from '@/components/analytics/AnalyticsStorageIndicators';
import AnalyticsTierIndicators from '@/components/analytics/AnalyticsTierIndicators';
import AnalyticsTopFolders from '@/components/analytics/AnalyticsTopFolders';
import AnalyticsTypeDistribution from '@/components/analytics/AnalyticsTypeDistribution';
import AnalyticsTrashIndicator from '@/components/analytics/AnalyticsTrashIndicator';
import AnalyticsUsageOverTimeChart from '@/components/analytics/AnalyticsUsageOverTimeChart';
import { type AnalyticsScreenState } from '@/components/analytics/useAnalyticsScreenState';
import { useNavigate } from 'react-router-dom';
import styles from './AnalyticsScreen.module.css';

interface AnalyticsOverviewScreenProps {
    state: AnalyticsScreenState;
}

const AnalyticsOverviewScreen = ({ state }: AnalyticsOverviewScreenProps) => {
    const navigate = useNavigate();
    const { t, data, healthStatusLabel, refresh } = state;

    return (
        <div className={styles.screen}>
            <div className={styles.intro}>
                <h2 className={styles.title}>{t('ANALYTICS_OVERVIEW_TITLE')}</h2>
                <p className={styles.description}>{t('ANALYTICS_OVERVIEW_DESCRIPTION')}</p>
            </div>

            <div className={styles.actions}>
                <Button variant="secondary" onClick={() => navigate(getFilesRecentRoute())}>
                    {t('ANALYTICS_ACTION_VIEW_RECENT')}
                </Button>
                <Button variant="secondary" onClick={() => void refresh()}>
                    {t('ANALYTICS_REFRESH')}
                </Button>
            </div>

            <AnalyticsStorageIndicators />
            <AnalyticsTierIndicators />
            <AnalyticsTrashIndicator />

            <div className={styles.grid}>
                <div className={styles.span4}>
                    <AnalyticsKpiCard
                        title={t('ANALYTICS_KPI_HOT_FOLDERS')}
                        value={String(data?.hot_folders.length ?? 0)}
                        helpText={(data?.hot_folders[0]?.path ?? '-').slice(0, 48)}
                    />
                </div>
                <div className={styles.span4}>
                    <AnalyticsKpiCard
                        title={t('ANALYTICS_KPI_INDEX_STATUS')}
                        value={healthStatusLabel}
                        helpText={t('ANALYTICS_KPI_INDEX_HELP')}
                    />
                </div>
                <div className={styles.span4}>
                    <AnalyticsKpiCard
                        title={t('ANALYTICS_KPI_AI_USAGE')}
                        value={(data?.ai_usage?.total ?? 0).toLocaleString()}
                        helpText={t('ANALYTICS_KPI_AI_USAGE_HELP', {
                            failures: String(data?.ai_usage?.failure ?? 0),
                            latency: String(data?.ai_usage?.avg_latency_ms ?? 0),
                        })}
                    />
                </div>
            </div>

            <div className={styles.grid}>
                <div className={styles.span6}>
                    <AnalyticsUsageOverTimeChart />
                </div>
                <div className={styles.span6}>
                    <AnalyticsTypeDistribution />
                </div>
                <div className={styles.span6}>
                    <AnalyticsTopFolders />
                </div>
                <div className={styles.span12}>
                    <AnalyticsLargestFiles />
                </div>
                <div className={styles.span6}>
                    <AnalyticsHotFolders />
                </div>
                <div className={styles.span6}>
                    <AnalyticsExtensionDistribution />
                </div>
                <div className={styles.span6}>
                    <AnalyticsDuplicatesSummary />
                </div>
                <div className={styles.span6}>
                    <AnalyticsDuplicatesPreview />
                </div>
                <div className={styles.span6}>
                    <AnalyticsIndexingHealth />
                </div>
            </div>
        </div>
    );
};

export default AnalyticsOverviewScreen;
