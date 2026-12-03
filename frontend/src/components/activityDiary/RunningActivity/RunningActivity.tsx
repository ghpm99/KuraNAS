import { formatElapsedDuration } from '@/shared/utils/formatElapsedDuration';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { useActivityDiary } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import Card from '@/components/ui/Card/Card';
import { Box, Button, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';

const RunningActivity = () => {
    const { runningActivity, stopRunningActivity, isStoppingActivity, getCurrentDuration } =
        useActivityDiary();
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();

    return (
        <Card title={t('ACTIVITY_RUNNING_TITLE')}>
            {!runningActivity ? (
                <Typography sx={{ color: 'text.secondary' }}>
                    {t('ACTIVITY_NONE_RUNNING')}
                </Typography>
            ) : (
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                    <Typography variant="h6">{runningActivity.name}</Typography>
                    {runningActivity.description && (
                        <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                            {runningActivity.description}
                        </Typography>
                    )}
                    <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                        {t('ACTIVITY_RUNNING_SINCE', {
                            time: formatDateTime(runningActivity.start_time, languageTag),
                        })}
                    </Typography>
                    <Typography variant="h4">
                        {formatElapsedDuration(getCurrentDuration(runningActivity.start_time))}
                    </Typography>
                    <Box>
                        <Button
                            variant="contained"
                            color="error"
                            disabled={isStoppingActivity}
                            onClick={stopRunningActivity}
                        >
                            {t('ACTIVITY_STOP')}
                        </Button>
                    </Box>
                </Box>
            )}
        </Card>
    );
};

export default RunningActivity;
