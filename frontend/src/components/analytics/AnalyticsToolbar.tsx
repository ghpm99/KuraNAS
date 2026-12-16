import Button from '@/components/ui/Button/Button';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsPeriod } from '@/components/analytics/useAnalyticsPeriod';
import { useRefreshAnalytics } from '@/components/analytics/useRefreshAnalytics';
import useCurrentTimeMs from '@/shared/hooks/useCurrentTimeMs';
import { useOldestAnalyticsUpdate } from '@/components/analytics/useOldestAnalyticsUpdate';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import { AnalyticsPeriod } from '@/types/analytics';
import { FormControl, InputLabel, MenuItem, Select } from '@mui/material';
import styles from './AnalyticsToolbar.module.css';

const FRESHNESS_TICK_MS = 30_000;

const AnalyticsToolbar = () => {
    const { t } = useI18n();
    const formatRelativeDate = useFormatRelativeDate();
    const { period, setPeriod } = useAnalyticsPeriod();
    const { refresh, isRefreshing } = useRefreshAnalytics();
    const oldestUpdate = useOldestAnalyticsUpdate();
    const currentTime = new Date(useCurrentTimeMs({ tickMs: FRESHNESS_TICK_MS }));

    return (
        <div className={styles.toolbar}>
            <div className={styles.summary}>
                <span className={styles.eyebrow}>{t('ANALYTICS_PERIOD')}</span>
            </div>
            <div className={styles.actions}>
                <FormControl size="small" className={styles.selectControl}>
                    <InputLabel id="analytics-period">{t('ANALYTICS_PERIOD')}</InputLabel>
                    <Select
                        labelId="analytics-period"
                        value={period}
                        label={t('ANALYTICS_PERIOD')}
                        onChange={(event) => setPeriod(event.target.value as AnalyticsPeriod)}
                    >
                        <MenuItem value="24h">24h</MenuItem>
                        <MenuItem value="7d">7d</MenuItem>
                        <MenuItem value="30d">30d</MenuItem>
                        <MenuItem value="90d">90d</MenuItem>
                    </Select>
                </FormControl>
                {oldestUpdate ? (
                    <span className={styles.updated}>
                        {t('ANALYTICS_UPDATED_AGO', {
                            time: formatRelativeDate(oldestUpdate.toISOString(), currentTime),
                        })}
                    </span>
                ) : null}
                <Button disabled={isRefreshing} onClick={() => void refresh()}>
                    {isRefreshing ? t('ANALYTICS_REFRESHING') : t('ANALYTICS_REFRESH')}
                </Button>
            </div>
        </div>
    );
};

export default AnalyticsToolbar;
