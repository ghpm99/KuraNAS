import {
    Alert,
    Button,
    Chip,
    CircularProgress,
    Dialog,
    DialogActions,
    DialogContent,
    DialogContentText,
    DialogTitle,
    LinearProgress,
    Link,
} from '@mui/material';
import { Download } from 'lucide-react';
import styles from './UpdatePanel.module.css';
import { useUpdatePanel } from './useUpdatePanel';

const UpdatePanel = () => {
    const {
        t,
        updateStatus,
        updateDetails,
        isCheckingUpdate,
        isCheckFailed,
        checkErrorMessage,
        retryStatusCheck,
        isConfirmOpen,
        openConfirmation,
        closeConfirmation,
        confirmUpdate,
        isApplyingUpdate,
        hasApplyFailed,
        applyErrorMessage,
        hasApplySucceeded,
        applySuccessMessage,
        isRestartRequired,
    } = useUpdatePanel();

    if (isCheckingUpdate) {
        return (
            <div className={styles.loading}>
                <CircularProgress size={24} />
            </div>
        );
    }

    if (isCheckFailed || !updateStatus) {
        return (
            <div className={styles.checkError}>
                <Alert
                    severity="error"
                    action={
                        <Button color="inherit" size="small" onClick={retryStatusCheck}>
                            {t('TRY_AGAIN')}
                        </Button>
                    }
                >
                    {checkErrorMessage}
                </Alert>
            </div>
        );
    }

    const isUpdateAvailable = updateStatus.update_available;
    const canStartUpdate = isUpdateAvailable && !isApplyingUpdate && !hasApplySucceeded;

    return (
        <div className={styles.panel}>
            <div className={styles.statusRow}>
                <Chip
                    label={
                        isUpdateAvailable
                            ? t('UPDATE_PANEL_AVAILABLE', { version: updateStatus.latest_version })
                            : t('UPDATE_PANEL_UP_TO_DATE', {
                                  version: updateStatus.current_version,
                              })
                    }
                    color={isUpdateAvailable ? 'warning' : 'success'}
                    variant="outlined"
                />
                {isUpdateAvailable && updateStatus.release_url && (
                    <Link href={updateStatus.release_url} target="_blank" rel="noopener noreferrer">
                        {t('UPDATE_PANEL_RELEASE_NOTES_LINK')}
                    </Link>
                )}
            </div>

            <dl className={styles.detailList}>
                {updateDetails.map((detail) => (
                    <div key={detail.label} className={styles.detailRow}>
                        <dt className={styles.detailLabel}>{detail.label}</dt>
                        <dd className={styles.detailValue}>{detail.value}</dd>
                    </div>
                ))}
            </dl>

            {updateStatus.release_notes && (
                <div className={styles.releaseNotes}>
                    <h3 className={styles.detailLabel}>{t('ABOUT_UPDATE_RELEASE_NOTES')}</h3>
                    <p className={styles.detailValue}>{updateStatus.release_notes}</p>
                </div>
            )}

            {isApplyingUpdate && (
                <div className={styles.progress} role="status">
                    <span>{t('UPDATE_PANEL_PROGRESS')}</span>
                    <LinearProgress />
                </div>
            )}

            {hasApplyFailed && (
                <Alert severity="error" data-testid="update-failure">
                    {applyErrorMessage}
                </Alert>
            )}

            {hasApplySucceeded && isRestartRequired && (
                <Alert severity="info" data-testid="update-restart-notice">
                    {applySuccessMessage}
                </Alert>
            )}

            {hasApplySucceeded && !isRestartRequired && (
                <Alert severity="success" data-testid="update-success">
                    {applySuccessMessage}
                </Alert>
            )}

            {isUpdateAvailable && (
                <div className={styles.actions}>
                    <Button
                        variant="contained"
                        color="primary"
                        startIcon={<Download size={16} />}
                        disabled={!canStartUpdate}
                        onClick={openConfirmation}
                    >
                        {hasApplyFailed ? t('TRY_AGAIN') : t('ABOUT_UPDATE_APPLY')}
                    </Button>
                </div>
            )}

            <Dialog open={isConfirmOpen} onClose={closeConfirmation}>
                <DialogTitle>{t('UPDATE_PANEL_CONFIRM_TITLE')}</DialogTitle>
                <DialogContent>
                    <DialogContentText>{t('UPDATE_PANEL_CONFIRM_BODY')}</DialogContentText>
                </DialogContent>
                <DialogActions>
                    <Button onClick={closeConfirmation}>{t('ACTION_CANCEL')}</Button>
                    <Button variant="contained" onClick={confirmUpdate}>
                        {t('UPDATE_PANEL_CONFIRM_ACTION')}
                    </Button>
                </DialogActions>
            </Dialog>
        </div>
    );
};

export default UpdatePanel;
