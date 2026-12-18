import CircularProgress from '@mui/material/CircularProgress';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import useAutoShutdownLastRun from './useAutoShutdownLastRun';
import styles from './AutoShutdownSettingsSection.module.css';

type AutoShutdownLastRunProps = {
    scheduleVersion: string | null;
};

const AutoShutdownLastRun = ({ scheduleVersion }: AutoShutdownLastRunProps) => {
    const { t } = useI18n();
    const appLanguageTag = useAppLanguageTag();
    const { lastRun, isLoading, hasError, loadError, retryLoad } =
        useAutoShutdownLastRun(scheduleVersion);

    if (isLoading) {
        return <CircularProgress size={16} />;
    }
    if (hasError || lastRun === null) {
        return (
            <SettingsSectionLoadError
                error={loadError}
                fallbackMessageKey="SETTINGS_AUTO_SHUTDOWN_LAST_RUN_LOAD_ERROR"
                onRetry={retryLoad}
            />
        );
    }

    const occurrenceDateTime = formatDateTime(lastRun.scheduled_at ?? undefined, appLanguageTag);
    const lineClassName = lastRun.is_failure ? styles.lastRunFailure : styles.description;

    return (
        <p className={lineClassName} data-testid="auto-shutdown-last-run">
            <strong>{t('SETTINGS_AUTO_SHUTDOWN_LAST_RUN_LABEL')}:</strong>{' '}
            {occurrenceDateTime ? `${occurrenceDateTime} — ` : ''}
            {lastRun.message}
        </p>
    );
};

export default AutoShutdownLastRun;
