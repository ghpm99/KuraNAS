import {
    Button,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    Typography,
} from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';

type ConfirmDialogProps = {
    isOpen: boolean;
    title: string;
    message: string;
    confirmLabel: string;
    isDestructive?: boolean;
    isConfirming?: boolean;
    onCancel: () => void;
    onConfirm: () => void;
};

/**
 * Modal asking the user to confirm an action.
 * The confirm button is red when `isDestructive` is true; both buttons are
 * disabled while `isConfirming` is true.
 */
const ConfirmDialog = ({
    isOpen,
    title,
    message,
    confirmLabel,
    isDestructive = false,
    isConfirming = false,
    onCancel,
    onConfirm,
}: ConfirmDialogProps) => {
    const { t } = useI18n();

    return (
        <Dialog open={isOpen} onClose={onCancel} maxWidth="xs" fullWidth>
            <DialogTitle>{title}</DialogTitle>
            <DialogContent>
                <Typography variant="body2">{message}</Typography>
            </DialogContent>
            <DialogActions>
                <Button onClick={onCancel} disabled={isConfirming}>
                    {t('ACTION_CANCEL')}
                </Button>
                <Button
                    onClick={onConfirm}
                    disabled={isConfirming}
                    variant="contained"
                    color={isDestructive ? 'error' : 'primary'}
                >
                    {confirmLabel}
                </Button>
            </DialogActions>
        </Dialog>
    );
};

export default ConfirmDialog;
