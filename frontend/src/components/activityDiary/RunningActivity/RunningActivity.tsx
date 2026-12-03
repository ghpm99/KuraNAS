import { useActivityDiary } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import { formatDate, formatDuration } from '@/utils';
import Card from '@/components/ui/Card/Card';
import { Box, Button, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';

const RunningActivity = () => {
    const { runningActivity, stopRunningActivity, isStoppingActivity, getCurrentDuration } =
        useActivityDiary();
    const { t } = useI18n();

    return (
        <Card title={t('ACTIVITY_RUNNING_TITLE')}>
            {!runningActivity ? (
                <Typography sx={{ color: 'text.secondary' }}>{t('ACTIVITY_NONE_RUNNING')}</Typography>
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
                            time: formatDate(runningActivity.start_time),
                        })}
                    </Typography>
                    <Typography variant="h4">
                        {formatDuration(getCurrentDuration(runningActivity.start_time))}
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
