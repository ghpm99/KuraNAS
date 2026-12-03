import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useSnackbar } from 'notistack';
import { useNavigate } from 'react-router-dom';
import { buildJobDetailUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { cancelJob, retryJob } from '@/service/jobs';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { JOB_DETAIL_QUERY_KEY, JOB_STEPS_QUERY_KEY, JOBS_LIST_QUERY_KEY } from './jobStatus';

export default function useJobActions(jobId: number) {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const queryClient = useQueryClient();
    const navigate = useNavigate();

    const refreshJobQueries = () =>
        Promise.all(
            [JOBS_LIST_QUERY_KEY, JOB_DETAIL_QUERY_KEY, JOB_STEPS_QUERY_KEY].map((queryKey) =>
                queryClient.invalidateQueries({ queryKey: [queryKey] })
            )
        );

    const cancelMutation = useMutation({
        mutationFn: () => cancelJob(jobId),
        onSuccess: refreshJobQueries,
        onError: (error) =>
            enqueueSnackbar(extractBackendErrorMessage(error) ?? t('JOBS_CANCEL_ERROR'), {
                variant: 'error',
            }),
    });

    const retryMutation = useMutation({
        mutationFn: () => retryJob(jobId),
        onSuccess: (retriedJob) => {
            void refreshJobQueries();
            navigate(buildJobDetailUrl(retriedJob.id));
        },
        onError: (error) =>
            enqueueSnackbar(extractBackendErrorMessage(error) ?? t('JOBS_RETRY_ERROR'), {
                variant: 'error',
            }),
    });

    return { cancelMutation, retryMutation };
}
