import { Box, Button, IconButton, Typography } from '@mui/material';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { useActivityDiary } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import { parseDiaryDayKey } from '@/components/providers/activityDiaryProvider/diaryDay';

const DaySelector = () => {
    const { selectedDay, isShowingToday, showPreviousDay, showNextDay, showToday } =
        useActivityDiary();
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();

    const dayLabel =
        isShowingToday || !selectedDay
            ? t('ACTIVITY_DIARY_TODAY')
            : new Intl.DateTimeFormat(languageTag, {
                  weekday: 'long',
                  day: '2-digit',
                  month: 'long',
                  year: 'numeric',
              }).format(parseDiaryDayKey(selectedDay));

    return (
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
            <IconButton aria-label={t('ACTIVITY_DIARY_PREVIOUS_DAY')} onClick={showPreviousDay}>
                <ChevronLeft />
            </IconButton>
            <Typography variant="subtitle1" component="span">
                {dayLabel}
            </Typography>
            <IconButton
                aria-label={t('ACTIVITY_DIARY_NEXT_DAY')}
                onClick={showNextDay}
                disabled={isShowingToday ?? true}
            >
                <ChevronRight />
            </IconButton>
            {!isShowingToday && (
                <Button size="small" onClick={showToday}>
                    {t('ACTIVITY_DIARY_GO_TO_TODAY')}
                </Button>
            )}
        </Box>
    );
};

export default DaySelector;
