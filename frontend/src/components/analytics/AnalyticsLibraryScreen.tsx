import AnalyticsIndexingHealth from '@/components/analytics/AnalyticsIndexingHealth';
import AnalyticsLibraryMediaTable from '@/components/analytics/AnalyticsLibraryMediaTable';
import AnalyticsProcessingFailures from '@/components/analytics/AnalyticsProcessingFailures';
import AnalyticsProcessingQueue from '@/components/analytics/AnalyticsProcessingQueue';
import AnalyticsRecentFiles from '@/components/analytics/AnalyticsRecentFiles';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './AnalyticsScreen.module.css';

const AnalyticsLibraryScreen = () => {
    const { t } = useI18n();

    return (
        <div className={styles.screen}>
            <div className={styles.intro}>
                <h2 className={styles.title}>{t('ANALYTICS_LIBRARY_TITLE')}</h2>
                <p className={styles.description}>{t('ANALYTICS_LIBRARY_DESCRIPTION')}</p>
            </div>

            <div className={styles.grid}>
                <div className={styles.span6}>
                    <AnalyticsLibraryMediaTable />
                </div>
                <div className={styles.span12}>
                    <AnalyticsProcessingFailures />
                </div>
                <div className={styles.span6}>
                    <AnalyticsProcessingQueue />
                </div>
                <div className={styles.span6}>
                    <AnalyticsIndexingHealth />
                </div>
                <div className={styles.span6}>
                    <AnalyticsRecentFiles />
                </div>
            </div>
        </div>
    );
};

export default AnalyticsLibraryScreen;
