import { ActivityDiaryData } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';

export const isActivityInProgress = (
    activity: Pick<ActivityDiaryData, 'ended_at' | 'end_time'>
): boolean => {
    if (activity.ended_at !== undefined) return activity.ended_at === null;
    return !activity.end_time?.HasValue;
};
