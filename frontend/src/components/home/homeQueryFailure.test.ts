import { buildHomeQueryFailure } from './homeQueryFailure';

describe('components/home/homeQueryFailure', () => {
    it('returns null while the query has not failed', () => {
        expect(
            buildHomeQueryFailure({ isError: false, error: null, refetch: jest.fn() })
        ).toBeNull();
    });

    it('exposes the backend message verbatim and refetches only that query', () => {
        const refetch = jest.fn();
        const failure = buildHomeQueryFailure({
            isError: true,
            error: { response: { data: { error: 'disk offline' } } },
            refetch,
        });

        expect(failure?.message).toBe('disk offline');
        failure?.retry();
        expect(refetch).toHaveBeenCalledTimes(1);
    });

    it('has no message when the server never answered', () => {
        const failure = buildHomeQueryFailure({
            isError: true,
            error: new Error('Network Error'),
            refetch: jest.fn(),
        });

        expect(failure?.message).toBeUndefined();
    });
});
