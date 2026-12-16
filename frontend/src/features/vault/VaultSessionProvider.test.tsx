import { act, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import VaultSessionProvider from './VaultSessionProvider';
import { vaultItemsQueryKey } from './vaultQueryKeys';
import { useVaultSession } from './vaultSessionContext';

const buildWrapper = (queryClient: QueryClient) => {
    const Wrapper = ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={queryClient}>
            <VaultSessionProvider>{children}</VaultSessionProvider>
        </QueryClientProvider>
    );
    return Wrapper;
};

describe('VaultSessionProvider', () => {
    it('starts without a session when rendered with no backend', () => {
        const { result } = renderHook(() => useVaultSession(), {
            wrapper: buildWrapper(new QueryClient()),
        });

        expect(result.current.sessionToken).toBeUndefined();
        expect(result.current.sessionExpiresAt).toBeUndefined();
    });

    it('keeps the token in memory and never in web storage or the url', () => {
        const queryClient = new QueryClient();
        const { result } = renderHook(() => useVaultSession(), {
            wrapper: buildWrapper(queryClient),
        });

        act(() => result.current.startSession('secret-token', '2026-12-16T12:05:00Z'));

        expect(result.current.sessionToken).toBe('secret-token');
        expect(JSON.stringify({ ...localStorage })).not.toContain('secret-token');
        expect(JSON.stringify({ ...sessionStorage })).not.toContain('secret-token');
        expect(document.cookie).not.toContain('secret-token');
        expect(window.location.href).not.toContain('secret-token');
    });

    it('renews the expiry while keeping the token', () => {
        const { result } = renderHook(() => useVaultSession(), {
            wrapper: buildWrapper(new QueryClient()),
        });

        act(() => result.current.startSession('secret-token', '2026-12-16T12:05:00Z'));
        act(() => result.current.renewSession('2026-12-16T12:10:00Z'));

        expect(result.current.sessionToken).toBe('secret-token');
        expect(result.current.sessionExpiresAt).toBe('2026-12-16T12:10:00Z');
    });

    it('drops the token and the cached items when the session ends', () => {
        const queryClient = new QueryClient();
        queryClient.setQueryData([...vaultItemsQueryKey, ''], { pages: [] });
        const { result } = renderHook(() => useVaultSession(), {
            wrapper: buildWrapper(queryClient),
        });

        act(() => result.current.startSession('secret-token', '2026-12-16T12:05:00Z'));
        act(() => result.current.endSession());

        expect(result.current.sessionToken).toBeUndefined();
        expect(queryClient.getQueryData([...vaultItemsQueryKey, ''])).toBeUndefined();
    });
});
