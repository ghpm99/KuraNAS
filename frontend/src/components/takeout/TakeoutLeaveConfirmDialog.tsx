import {
    Button,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    Typography,
} from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';

type TakeoutLeaveConfirmDialogProps = {
    isOpen: boolean;
    onStay: () => void;
    onLeave: () => void;
};

const TakeoutLeaveConfirmDialog = ({ isOpen, onStay, onLeave }: TakeoutLeaveConfirmDialogProps) => {
    const { t } = useI18n();

    return (
        <Dialog open={isOpen} onClose={onStay} maxWidth="xs" fullWidth>
            <DialogTitle>{t('TAKEOUT_LEAVE_CONFIRM_TITLE')}</DialogTitle>
            <DialogContent>
                <Typography variant="body2">{t('TAKEOUT_LEAVE_CONFIRM_MESSAGE')}</Typography>
            </DialogContent>
            <DialogActions>
                <Button onClick={onStay} variant="contained">
                    {t('TAKEOUT_LEAVE_CONFIRM_STAY')}
                </Button>
                <Button onClick={onLeave}>{t('TAKEOUT_LEAVE_CONFIRM_LEAVE')}</Button>
            </DialogActions>
        </Dialog>
    );
};

export default TakeoutLeaveConfirmDialog;
