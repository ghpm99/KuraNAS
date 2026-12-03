import { formatElapsedDuration } from '@/shared/utils/formatElapsedDuration';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { useActivityDiary } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import Card from '@/components/ui/Card/Card';
import {
    CircularProgress,
    IconButton,
    Table,
    TableContainer,
    TableBody,
    TableCell,
    TableHead,
    TableRow,
    Tooltip,
    Typography,
} from '@mui/material';
import { Copy, Pencil, Trash2 } from 'lucide-react';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import { ActivityDiaryData } from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import ActivityEditDialog from '../ActivityEditDialog';
import { isActivityInProgress } from './isActivityInProgress';

const noop = () => undefined;

const ActivityList = () => {
    const {
        data,
        getCurrentDuration,
        copyActivity,
        deleteActivity,
        deletingActivityId,
        isEntriesLoading,
        hasEntriesError,
        entriesErrorMessage,
        hasMoreEntries,
        isFetchingMoreEntries,
        isEntriesNextPageError,
        loadMoreEntries,
        reloadEntries,
    } = useActivityDiary();
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();
    const [activityPendingDeletion, setActivityPendingDeletion] = useState<
        ActivityDiaryData | undefined
    >(undefined);

    const [activityBeingEdited, setActivityBeingEdited] = useState<ActivityDiaryData | undefined>(
        undefined
    );

    const closeEditDialog = () => setActivityBeingEdited(undefined);

    const cancelDeletion = () => setActivityPendingDeletion(undefined);

    const confirmDeletion = () => {
        if (activityPendingDeletion) deleteActivity?.(activityPendingDeletion);
        setActivityPendingDeletion(undefined);
    };

    const renderBody = () => {
        if (isEntriesLoading) {
            return <CircularProgress size={24} role="progressbar" aria-label={t('LOADING')} />;
        }
        return (
            <ListFeedback
                isEmpty={!data?.entries?.items?.length}
                isError={Boolean(hasEntriesError)}
                isNextPageError={Boolean(isEntriesNextPageError)}
                errorTitle={t('ACTIVITY_DIARY_LOAD_ERROR')}
                errorMessage={entriesErrorMessage}
                onRetry={reloadEntries ?? noop}
                hasNextPage={Boolean(hasMoreEntries)}
                isFetchingNextPage={Boolean(isFetchingMoreEntries)}
                onLoadMore={loadMoreEntries ?? noop}
                emptyState={<Typography>{t('NO_ACTIVITIES')}</Typography>}
            >
                <TableContainer>
                    <Table>
                        <TableHead>
                            <TableRow>
                                <TableCell>{t('NAME')}</TableCell>
                                <TableCell>{t('DESCRIPTION')}</TableCell>
                                <TableCell>{t('START')}</TableCell>
                                <TableCell>{t('END')}</TableCell>
                                <TableCell>{t('DURATION')}</TableCell>
                                <TableCell>{t('ACTION')}</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {data?.entries?.items.map((activity) => {
                                const isInProgress = isActivityInProgress(activity);
                                return (
                                    <TableRow
                                        key={activity.id}
                                        sx={isInProgress ? { bgcolor: 'action.hover' } : undefined}
                                    >
                                        <TableCell>{activity.name}</TableCell>
                                        <TableCell>{activity.description || '-'}</TableCell>
                                        <TableCell>
                                            {formatDateTime(activity.start_time, languageTag)}
                                        </TableCell>
                                        <TableCell>
                                            {isInProgress
                                                ? t('IN_PROGRESS')
                                                : formatDateTime(
                                                      activity.ended_at ??
                                                          activity.end_time?.Value ??
                                                          '',
                                                      languageTag
                                                  )}
                                        </TableCell>
                                        <TableCell>
                                            {isInProgress
                                                ? formatElapsedDuration(
                                                      getCurrentDuration(activity.start_time)
                                                  )
                                                : formatElapsedDuration(activity.duration)}
                                        </TableCell>
                                        <TableCell>
                                            <Tooltip title={t('ACTIVITY_REPEAT')}>
                                                <IconButton
                                                    size="small"
                                                    aria-label={t('ACTIVITY_REPEAT')}
                                                    onClick={() => copyActivity(activity)}
                                                >
                                                    <Copy size={16} />
                                                </IconButton>
                                            </Tooltip>
                                            <Tooltip title={t('ACTIVITY_EDIT')}>
                                                <IconButton
                                                    size="small"
                                                    aria-label={t('ACTIVITY_EDIT')}
                                                    onClick={() => setActivityBeingEdited(activity)}
                                                >
                                                    <Pencil size={16} />
                                                </IconButton>
                                            </Tooltip>
                                            <Tooltip title={t('ACTIVITY_DELETE')}>
                                                <span>
                                                    <IconButton
                                                        size="small"
                                                        aria-label={t('ACTIVITY_DELETE')}
                                                        disabled={
                                                            deletingActivityId === activity.id
                                                        }
                                                        onClick={() =>
                                                            setActivityPendingDeletion(activity)
                                                        }
                                                    >
                                                        <Trash2 size={16} />
                                                    </IconButton>
                                                </span>
                                            </Tooltip>
                                        </TableCell>
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </Table>
                </TableContainer>
            </ListFeedback>
        );
    };

    return (
        <Card title={t('REGISTERED_ACTIVITIES_TITLE')}>
            {renderBody()}
            {activityBeingEdited && (
                <ActivityEditDialog
                    key={activityBeingEdited.id}
                    activity={activityBeingEdited}
                    onClose={closeEditDialog}
                />
            )}
            <ConfirmDialog
                isOpen={Boolean(activityPendingDeletion)}
                title={t('ACTIVITY_DELETE_CONFIRM_TITLE')}
                message={t('ACTIVITY_DELETE_CONFIRM_MESSAGE', {
                    name: activityPendingDeletion?.name ?? '',
                })}
                confirmLabel={t('ACTIVITY_DELETE')}
                isDestructive
                onCancel={cancelDeletion}
                onConfirm={confirmDeletion}
            />
        </Card>
    );
};

export default ActivityList;
