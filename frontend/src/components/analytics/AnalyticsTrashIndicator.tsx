import { Link as RouterLink } from 'react-router-dom';
import { Link } from '@mui/material';
import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsFormatters } from '@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters';
import AnalyticsKpiCard from '@/components/analytics/AnalyticsKpiCard';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { getAnalyticsTrash } from '@/service/analytics';
import styles from './AnalyticsScreen.module.css';

const AnalyticsTrashIndicator = () => {
    const { t } = useI18n();
    const { formatBytes } = useAnalyticsFormatters();
    const trashBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'trash'],
        fetchBlock: getAnalyticsTrash,
    });
    const trash = trashBlock.data;

    return (
        <AnalyticsSection
            title={t('ANALYTICS_TRASH_SECTION')}
            loading={trashBlock.status === 'pending'}
            errorKey={trashBlock.status === 'error' ? 'ANALYTICS_TRASH_LOAD_ERROR' : undefined}
            errorMessage={trashBlock.errorMessage}
            onRetry={trashBlock.retry}
        >
            {trash ? (
                <div className={styles.grid}>
                    <div className={styles.span6}>
                        <AnalyticsKpiCard
                            title={t('ANALYTICS_TRASH_FILES')}
                            value={trash.item_count.toLocaleString()}
                            helpText={`${t('ANALYTICS_TRASH_SPACE')}: ${formatBytes(trash.size_bytes)}`}
                        />
                    </div>
                    <div className={styles.span6}>
                        <Link component={RouterLink} to={appRoutes.trash}>
                            {t('ANALYTICS_TRASH_OPEN')}
                        </Link>
                    </div>
                </div>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsTrashIndicator;
