export type EnvLoadFailureKind = 'loopbackOnly' | 'serverUnreachable' | 'httpError';

type FailureShape = {
    response?: { data?: { reason?: unknown } };
};

export const classifyEnvLoadFailure = (error: unknown): EnvLoadFailureKind => {
    const failure = error as FailureShape | null | undefined;
    if (!failure?.response) {
        return 'serverUnreachable';
    }
    if (failure.response.data?.reason === 'loopback_only') {
        return 'loopbackOnly';
    }
    return 'httpError';
};
