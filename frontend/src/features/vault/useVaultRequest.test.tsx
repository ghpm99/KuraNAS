import { act, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import VaultSessionProvider from './VaultSessionProvider';
import { useVaultSession } from './vaultSessionContext';
import useVaultRequest from './useVaultRequest';

const Wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={new QueryClient()}>
        <VaultSessionProvider>{children}</VaultSessionProvider>
    </QueryClientProvider>
);

const renderRequestHook = () =>
    renderHook(() => ({ runVaultRequest: useVaultRequest(), session: useVaultSession() }), {
        wrapper: Wrapper,
    });

describe('useVaultRequest', () => {
    it('refuses to run a request while the vault is locked', async () => {
        const { result } = renderRequestHook();

        await expect(result.current.runVaultRequest(jest.fn())).rejects.toThrow('vault is locked');
    });

    it('sends the token and renews the idle deadline from the response header', async () => {
        const { result } = renderRequestHook();
        act(() => result.current.session.startSession('open-token', '2026-12-16T12:05:00Z'));
        const call = jest.fn().mockResolvedValue({
            data: { ok: true },
            sessionExpiresAt: '2026-12-16T12:10:00Z',
        });

        let responseData: unknown;
        await act(async () => {
            responseData = await result.current.runVaultRequest(call);
        });

        expect(call).toHaveBeenCalledWith('open-token');
        expect(responseData).toEqual({ ok: true });
        expect(result.current.session.sessionExpiresAt).toBe('2026-12-16T12:10:00Z');
    });

    it('ends the session when the server answers 401 locked', async () => {
        const { result } = renderRequestHook();
        act(() => result.current.session.startSession('open-token', '2026-12-16T12:05:00Z'));
        const lockedError = { response: { status: 401, data: { error: 'x', reason: 'locked' } } };

        await act(async () => {
            await expect(
                result.current.runVaultRequest(() => Promise.reject(lockedError))
            ).rejects.toBe(lockedError);
        });

        expect(result.current.session.sessionToken).toBeUndefined();
    });

    it('keeps the session on other errors', async () => {
        const { result } = renderRequestHook();
        act(() => result.current.session.startSession('open-token', '2026-12-16T12:05:00Z'));

        await act(async () => {
            await expect(
                result.current.runVaultRequest(() => Promise.reject({ response: { status: 500 } }))
            ).rejects.toBeDefined();
        });

        expect(result.current.session.sessionToken).toBe('open-token');
    });
});
