import useI18n from '@/components/i18n/provider/i18nContext';
import { runBackupNow } from '@/service/backup';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';

const useBackupRunNow = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();

    const runNowMutation = useMutation({
        mutationFn: runBackupNow,
        onSuccess: () => {
            enqueueSnackbar(t('SETTINGS_BACKUP_RUN_NOW_QUEUED'), { variant: 'success' });
            void queryClient.invalidateQueries({ queryKey: ['backup-status'] });
        },
        onError: (error) => {
            enqueueSnackbar(
                extractBackendErrorMessage(error) ?? t('SETTINGS_BACKUP_RUN_NOW_ERROR'),
                { variant: 'error' }
            );
        },
    });

    return { isRunning: runNowMutation.isPending, runNow: () => runNowMutation.mutate() };
};

export default useBackupRunNow;
