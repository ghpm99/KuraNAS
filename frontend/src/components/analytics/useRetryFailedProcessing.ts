import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import { retryFailedProcessing } from '@/service/analytics';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { ProcessingRetryResult, ProcessingStage } from '@/types/analytics';

export const useRetryFailedProcessing = () => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();

    const mutation = useMutation({
        mutationFn: (stage: ProcessingStage | undefined) => retryFailedProcessing(stage),
        onSuccess: async (retryResult: ProcessingRetryResult) => {
            if (retryResult.job_id === null) {
                enqueueSnackbar(t('ANALYTICS_FAILURES_RETRY_NOTHING'), { variant: 'info' });
                return;
            }
            enqueueSnackbar(t('ANALYTICS_FAILURES_RETRY_QUEUED'), { variant: 'success' });
            await Promise.all([
                queryClient.invalidateQueries({ queryKey: ['analytics', 'processing-failures'] }),
                queryClient.invalidateQueries({ queryKey: ['analytics', 'library'] }),
            ]);
        },
        onError: (error: unknown) => {
            enqueueSnackbar(
                extractBackendErrorMessage(error) ?? t('ANALYTICS_FAILURES_RETRY_ERROR'),
                { variant: 'error' }
            );
        },
    });

    return {
        retryFailures: (stage: ProcessingStage | undefined) => mutation.mutate(stage),
        isRetrying: mutation.isPending,
    };
};
