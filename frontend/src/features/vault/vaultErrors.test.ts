import { isVaultLockedError, isVaultUnavailableError, readVaultUnlockFailure } from './vaultErrors';

const buildResponseError = (status: number, data: Record<string, unknown>) => ({
    response: { status, data },
});

describe('vaultErrors', () => {
    it('tolerates errors without a response', () => {
        expect(isVaultLockedError(undefined)).toBe(false);
        expect(isVaultUnavailableError(null)).toBe(false);
        expect(readVaultUnlockFailure(new Error('network'))).toEqual({
            message: undefined,
            remainingAttempts: undefined,
            lockedUntil: undefined,
        });
    });

    it('recognizes a locked session response', () => {
        expect(isVaultLockedError(buildResponseError(401, { error: 'x', reason: 'locked' }))).toBe(
            true
        );
    });

    it('does not treat a wrong code as a locked session', () => {
        expect(
            isVaultLockedError(buildResponseError(401, { error: 'x', remaining_attempts: 3 }))
        ).toBe(false);
    });

    it('recognizes the unavailable vault', () => {
        expect(isVaultUnavailableError(buildResponseError(503, { error: 'sem chave' }))).toBe(true);
    });

    it('reads remaining attempts from a wrong code', () => {
        expect(
            readVaultUnlockFailure(
                buildResponseError(401, { error: 'Código inválido', remaining_attempts: 4 })
            )
        ).toEqual({ message: 'Código inválido', remainingAttempts: 4, lockedUntil: undefined });
    });

    it('reads the block deadline from a 429', () => {
        expect(
            readVaultUnlockFailure(
                buildResponseError(429, {
                    error: 'Bloqueado',
                    locked_until: '2026-12-16T12:05:00Z',
                })
            )
        ).toEqual({
            message: 'Bloqueado',
            remainingAttempts: undefined,
            lockedUntil: '2026-12-16T12:05:00Z',
        });
    });
});
