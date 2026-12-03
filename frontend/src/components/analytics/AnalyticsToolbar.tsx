import Button from '@/components/ui/Button/Button';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAnalyticsPeriod } from '@/components/analytics/useAnalyticsPeriod';
import { useRefreshAnalytics } from '@/components/analytics/useRefreshAnalytics';
import { AnalyticsPeriod } from '@/types/analytics';
import { FormControl, InputLabel, MenuItem, Select } from '@mui/material';
import styles from './AnalyticsToolbar.module.css';

const AnalyticsToolbar = () => {
    const { t } = useI18n();
    const { period, setPeriod } = useAnalyticsPeriod();
    const refreshAnalytics = useRefreshAnalytics();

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
                <Button onClick={() => void refreshAnalytics()}>{t('ANALYTICS_REFRESH')}</Button>
            </div>
        </div>
    );
};

export default AnalyticsToolbar;
