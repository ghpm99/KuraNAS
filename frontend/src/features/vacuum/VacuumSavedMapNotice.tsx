import { Alert, AlertTitle } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import styles from './VacuumSavedMapNotice.module.css';

type VacuumSavedMapNoticeProps = {
    readAt: string | undefined;
    cloudFailure: string;
};

const VacuumSavedMapNotice = ({ readAt, cloudFailure }: VacuumSavedMapNoticeProps) => {
    const { t } = useI18n();
    const appLanguageTag = useAppLanguageTag();
    const savedDate = formatDateTime(readAt, appLanguageTag) || '-';

    return (
        <Alert severity="warning" role="status" className={styles.notice}>
            <AlertTitle>{t('VACUUM_MAP_SAVED_TITLE', { date: savedDate })}</AlertTitle>
            <p className={styles.explanation}>{cloudFailure}</p>
            <p className={styles.explanation}>{t('VACUUM_MAP_SAVED_WARNING')}</p>
        </Alert>
    );
};

export default VacuumSavedMapNotice;
