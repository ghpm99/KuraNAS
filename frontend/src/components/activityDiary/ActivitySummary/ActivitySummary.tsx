import { formatElapsedDuration } from '@/shared/utils/formatElapsedDuration';
import { useActivityDiary } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import Card from '@/components/ui/Card/Card';
import { Box, CircularProgress, Grid, Typography } from '@mui/material';
import ErrorState from '@/components/errorState/errorState';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { ReactNode } from 'react';

function SummaryItem({
    title,
    value,
    subtitle,
}: {
    title: string;
    value: ReactNode;
    subtitle?: string;
}) {
    return (
        <Box>
            <Typography
                variant="body2"
                gutterBottom
                sx={{
                    color: 'text.secondary',
                }}
            >
                {title}
            </Typography>
            <Typography variant="h5">{value}</Typography>
            {subtitle && (
                <Typography
                    variant="caption"
                    sx={{
                        color: 'text.secondary',
                    }}
                >
                    {subtitle}
                </Typography>
            )}
        </Box>
    );
}

const ActivitySummary = () => {
    const { data, isSummaryLoading, hasSummaryError, summaryErrorMessage, retrySummary } =
        useActivityDiary();
    const { t } = useI18n();
    const activities = data?.summary?.activities ?? [];

    if (isSummaryLoading) {
        return (
            <Card title={t('DAY_SUMMARY_TITLE')}>
                <CircularProgress size={24} aria-label={t('LOADING')} />
            </Card>
        );
    }

    if (hasSummaryError) {
        return (
            <Card title={t('DAY_SUMMARY_TITLE')}>
                <ErrorState
                    title={t('ACTIVITY_DIARY_SUMMARY_LOAD_ERROR')}
                    backendMessage={summaryErrorMessage}
                    onRetry={retrySummary}
                />
            </Card>
        );
    }

    return (
        <Card title={t('DAY_SUMMARY_TITLE')}>
            <Grid container spacing={3}>
                <Grid size={{ xs: 12, sm: 4 }}>
                    <SummaryItem
                        title={t('TOTAL_ACTIVITIES')}
                        value={data?.summary?.total_activities}
                    />
                </Grid>
                <Grid size={{ xs: 12, sm: 4 }}>
                    <SummaryItem
                        title={t('TOTAL_WORKED_TIME')}
                        value={formatElapsedDuration(data?.summary?.total_time_spent_seconds)}
                    />
                </Grid>
                <Grid size={{ xs: 12, sm: 4 }}>
                    <SummaryItem
                        title={t('LONGEST_ACTIVITY')}
                        value={data?.summary?.longest_activity?.name}
                        subtitle={formatElapsedDuration(
                            data?.summary?.longest_activity?.duration_seconds
                        )}
                    />
                </Grid>
            </Grid>
            <Box sx={{ mt: 3 }}>
                {activities.length === 0 ? (
                    <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                        {t('ACTIVITY_SUMMARY_EMPTY_DAY')}
                    </Typography>
                ) : (
                    <>
                        <Typography variant="subtitle2" gutterBottom>
                            {t('ACTIVITY_SUMMARY_BY_ACTIVITY')}
                        </Typography>
                        <Box component="ul" sx={{ listStyle: 'none', p: 0, m: 0 }}>
                            {activities.map((activity) => (
                                <Box
                                    component="li"
                                    key={activity.name}
                                    sx={{
                                        display: 'flex',
                                        gap: 2,
                                        justifyContent: 'space-between',
                                    }}
                                >
                                    <Typography variant="body2">{activity.name}</Typography>
                                    <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                                        {formatElapsedDuration(activity.duration_seconds)}
                                        {activity.occurrences > 1 &&
                                            ` · ${t('ACTIVITY_OCCURRENCES', { count: String(activity.occurrences) })}`}
                                    </Typography>
                                </Box>
                            ))}
                        </Box>
                    </>
                )}
            </Box>
        </Card>
    );
};

export default ActivitySummary;
