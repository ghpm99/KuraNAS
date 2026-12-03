import { Button } from '@mui/material';
import { RefreshCw } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useActivityDiary } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';

const ActivityDiaryReloadButton = () => {
    const { t } = useI18n();
    const { reloadDiary } = useActivityDiary();

    return (
        <Button size="small" startIcon={<RefreshCw size={14} />} onClick={() => reloadDiary?.()}>
            {t('ACTIVITY_DIARY_RELOAD')}
        </Button>
    );
};

export default ActivityDiaryReloadButton;
