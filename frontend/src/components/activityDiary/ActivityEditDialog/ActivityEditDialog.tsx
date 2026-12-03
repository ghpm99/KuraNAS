import {
    Alert,
    Button,
    Checkbox,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    FormControlLabel,
    Stack,
    TextField,
} from '@mui/material';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import {
    ActivityDiaryData,
    useActivityDiary,
} from '@/components/providers/activityDiaryProvider/ActivityDiaryContext';
import { findActivityFormErrorKey } from '@/components/providers/activityDiaryProvider/activityFormValidation';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { isActivityInProgress } from '../ActivityList/isActivityInProgress';
import { resolveEditedInstant, toLocalDateTimeInputValue } from './localDateTimeInput';

type ActivityEditDialogProps = {
    activity: ActivityDiaryData;
    onClose: () => void;
};

const ActivityEditDialog = ({ activity, onClose }: ActivityEditDialogProps) => {
    const { t } = useI18n();
    const { editActivity, isEditingActivity } = useActivityDiary();
    const [name, setName] = useState(activity.name ?? '');
    const [description, setDescription] = useState(activity.description ?? '');
    const [startInput, setStartInput] = useState(toLocalDateTimeInputValue(activity.start_time));
    const originalEndedAt = activity.ended_at ?? activity.end_time?.Value;
    const [endInput, setEndInput] = useState(toLocalDateTimeInputValue(originalEndedAt));
    const [isInProgress, setIsInProgress] = useState(isActivityInProgress(activity));
    const [errorMessage, setErrorMessage] = useState<string | undefined>(undefined);

    const save = async () => {
        const validationErrorKey = findActivityFormErrorKey({ name, description });
        if (validationErrorKey) {
            setErrorMessage(t(validationErrorKey));
            return;
        }
        const startTime = resolveEditedInstant(startInput, activity.start_time);
        const endedAt = isInProgress ? null : resolveEditedInstant(endInput, originalEndedAt);
        if (!startTime || endedAt === undefined) {
            setErrorMessage(t('ACTIVITY_EDIT_ERROR'));
            return;
        }
        setErrorMessage(undefined);
        try {
            await editActivity?.(activity.id, {
                name: name.trim(),
                description,
                start_time: startTime,
                ended_at: endedAt,
            });
            onClose();
        } catch (saveError) {
            setErrorMessage(extractBackendErrorMessage(saveError) ?? t('ACTIVITY_EDIT_ERROR'));
        }
    };

    return (
        <Dialog open onClose={isEditingActivity ? undefined : onClose} maxWidth="sm" fullWidth>
            <DialogTitle>{t('ACTIVITY_EDIT_TITLE')}</DialogTitle>
            <DialogContent>
                <Stack spacing={2} sx={{ pt: 1 }}>
                    {errorMessage && <Alert severity="error">{errorMessage}</Alert>}
                    <TextField
                        label={t('ACTIVITY_NAME_LABEL')}
                        value={name}
                        onChange={(event) => setName(event.target.value)}
                        fullWidth
                    />
                    <TextField
                        label={t('ACTIVITY_DESCRIPTION_LABEL')}
                        value={description}
                        onChange={(event) => setDescription(event.target.value)}
                        multiline
                        minRows={2}
                        fullWidth
                    />
                    <TextField
                        label={t('ACTIVITY_EDIT_START')}
                        type="datetime-local"
                        value={startInput}
                        onChange={(event) => setStartInput(event.target.value)}
                        slotProps={{ inputLabel: { shrink: true } }}
                        fullWidth
                    />
                    <TextField
                        label={t('ACTIVITY_EDIT_END')}
                        type="datetime-local"
                        value={endInput}
                        disabled={isInProgress}
                        onChange={(event) => setEndInput(event.target.value)}
                        slotProps={{ inputLabel: { shrink: true } }}
                        fullWidth
                    />
                    <FormControlLabel
                        control={
                            <Checkbox
                                checked={isInProgress}
                                onChange={(event) => setIsInProgress(event.target.checked)}
                            />
                        }
                        label={t('ACTIVITY_EDIT_IN_PROGRESS')}
                    />
                </Stack>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose} disabled={isEditingActivity}>
                    {t('ACTION_CANCEL')}
                </Button>
                <Button variant="contained" onClick={save} disabled={isEditingActivity}>
                    {t('ACTIVITY_EDIT_SAVE')}
                </Button>
            </DialogActions>
        </Dialog>
    );
};

export default ActivityEditDialog;
