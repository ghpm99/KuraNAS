import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';

export type HomeQueryFailure = {
    message: string | undefined;
    retry: () => void;
};

type FailableQuery = {
    isError: boolean;
    error: unknown;
    refetch: () => unknown;
};

export const buildHomeQueryFailure = (query: FailableQuery): HomeQueryFailure | null => {
    if (!query.isError) {
        return null;
    }

    return {
        message: extractBackendErrorMessage(query.error),
        retry: () => {
            void query.refetch();
        },
    };
};
