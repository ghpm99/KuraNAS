import { getFilesRecentRoute } from '@/app/routes';
import Button from '@/components/ui/Button/Button';
import AnalyticsAIUsage from '@/components/analytics/AnalyticsAIUsage';
import AnalyticsDuplicatesPreview from '@/components/analytics/AnalyticsDuplicatesPreview';
import AnalyticsDuplicatesSummary from '@/components/analytics/AnalyticsDuplicatesSummary';
import AnalyticsExtensionDistribution from '@/components/analytics/AnalyticsExtensionDistribution';
import AnalyticsIndexingHealth from '@/components/analytics/AnalyticsIndexingHealth';
import AnalyticsHotFolders from '@/components/analytics/AnalyticsHotFolders';
import AnalyticsLargestFiles from '@/components/analytics/AnalyticsLargestFiles';
import AnalyticsStorageIndicators from '@/components/analytics/AnalyticsStorageIndicators';
import AnalyticsTierIndicators from '@/components/analytics/AnalyticsTierIndicators';
import AnalyticsTopFolders from '@/components/analytics/AnalyticsTopFolders';
import AnalyticsTypeDistribution from '@/components/analytics/AnalyticsTypeDistribution';
import AnalyticsTrashIndicator from '@/components/analytics/AnalyticsTrashIndicator';
import AnalyticsUsageOverTimeChart from '@/components/analytics/AnalyticsUsageOverTimeChart';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useRefreshAnalytics } from '@/components/analytics/useRefreshAnalytics';
import { useNavigate } from 'react-router-dom';
import styles from './AnalyticsScreen.module.css';

const AnalyticsOverviewScreen = () => {
    const navigate = useNavigate();
    const { t } = useI18n();
    const refreshAnalytics = useRefreshAnalytics();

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
                <Button variant="secondary" onClick={() => void refreshAnalytics()}>
                    {t('ANALYTICS_REFRESH')}
                </Button>
            </div>

            <AnalyticsStorageIndicators />
            <AnalyticsTierIndicators />
            <AnalyticsTrashIndicator />
            <AnalyticsAIUsage />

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
