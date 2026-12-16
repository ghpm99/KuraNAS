import { act, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultIdleIndicator from './VaultIdleIndicator';
import { useVaultSession } from './vaultSessionContext';
import WithOpenVaultSession from './WithOpenVaultSession';

const mockGet = jest.fn();

const itemsProbeCalls = () => mockGet.mock.calls.filter(([url]) => url === '/vault/items');

jest.mock('@/service', () => ({
    apiBase: { get: (...args: unknown[]) => mockGet(...args) },
}));

const SessionToken = () => (
    <span data-testid="session-token">{useVaultSession().sessionToken}</span>
);

describe('VaultIdleIndicator', () => {
    beforeEach(() => {
        mockGet.mockReset();
        jest.useFakeTimers();
        jest.setSystemTime(new Date('2026-12-16T12:00:00Z'));
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('renders nothing without a session and without a backend', () => {
        renderWithoutBackend(<VaultIdleIndicator />);

        expect(screen.queryByRole('timer')).not.toBeInTheDocument();
    });

    it('counts down to the idle lock', async () => {
        renderWithoutBackend(
            <WithOpenVaultSession sessionExpiresAt="2026-12-16T12:05:00Z">
                <VaultIdleIndicator />
            </WithOpenVaultSession>
        );
        await act(async () => {
            await jest.advanceTimersByTimeAsync(10);
        });

        expect(screen.getByRole('timer')).toHaveTextContent('VAULT_IDLE_COUNTDOWN');
        await act(async () => {
            await jest.advanceTimersByTimeAsync(60_000);
        });
        expect(itemsProbeCalls()).toHaveLength(0);
    });

    it('confirms with the server at the deadline and locks on 401 locked', async () => {
        mockGet.mockRejectedValue({
            response: { status: 401, data: { error: 'Cofre trancado', reason: 'locked' } },
        });
        renderWithoutBackend(
            <WithOpenVaultSession sessionExpiresAt="2026-12-16T12:05:00Z">
                <SessionToken />
                <VaultIdleIndicator />
            </WithOpenVaultSession>
        );
        await act(async () => {
            await jest.advanceTimersByTimeAsync(10);
        });
        expect(screen.getByTestId('session-token')).toHaveTextContent('test-session-token');

        await act(async () => {
            await jest.advanceTimersByTimeAsync(10 * 60_000);
        });

        expect(itemsProbeCalls()).toHaveLength(1);
        expect(screen.queryByTestId('session-token')).not.toBeInTheDocument();
    });
});
