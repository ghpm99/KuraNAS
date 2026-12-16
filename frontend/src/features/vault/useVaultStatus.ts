import { useQuery } from '@tanstack/react-query';
import { getVaultStatus } from '@/service/vault';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { isVaultUnavailableError } from './vaultErrors';
import { vaultStatusQueryKey } from './vaultQueryKeys';

const useVaultStatus = () => {
    const statusQuery = useQuery({
        queryKey: vaultStatusQueryKey,
        queryFn: () => getVaultStatus(),
        retry: false,
        refetchOnWindowFocus: false,
    });
    const { refetch } = statusQuery;

    return {
        status: statusQuery.data,
        isLoading: statusQuery.isPending,
        isUnavailable: statusQuery.isError && isVaultUnavailableError(statusQuery.error),
        isError: statusQuery.isError,
        errorMessage: extractBackendErrorMessage(statusQuery.error),
        retry: () => {
            void refetch();
        },
    };
};

export default useVaultStatus;
