import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultRecoveryCodes from './VaultRecoveryCodes';

const codes = ['aaaa-bbbb', 'cccc-dddd'];

describe('VaultRecoveryCodes', () => {
    it('renders without a backend and keeps Continue disabled', () => {
        renderWithoutBackend(
            <VaultRecoveryCodes
                recoveryCodes={codes}
                continueLabel="Seguir"
                onContinue={jest.fn()}
            />
        );

        expect(screen.getByText('aaaa-bbbb')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Seguir' })).toBeDisabled();
    });

    it('enables Continue only after the codes are acknowledged', () => {
        const onContinue = jest.fn();
        renderWithoutBackend(
            <VaultRecoveryCodes
                recoveryCodes={codes}
                continueLabel="Seguir"
                onContinue={onContinue}
            />
        );

        fireEvent.click(screen.getByLabelText('VAULT_RECOVERY_CODES_SAVED'));
        fireEvent.click(screen.getByRole('button', { name: 'Seguir' }));

        expect(onContinue).toHaveBeenCalledTimes(1);
    });

    it('copies every code, one per line', async () => {
        const writeText = jest.fn().mockResolvedValue(undefined);
        Object.assign(navigator, { clipboard: { writeText } });
        renderWithoutBackend(
            <VaultRecoveryCodes
                recoveryCodes={codes}
                continueLabel="Seguir"
                onContinue={jest.fn()}
            />
        );

        fireEvent.click(screen.getByRole('button', { name: 'COPY' }));

        await waitFor(() => expect(writeText).toHaveBeenCalledWith('aaaa-bbbb\ncccc-dddd'));
    });

    it('downloads the codes as a file', () => {
        Object.assign(URL, {
            createObjectURL: jest.fn(() => 'blob:x'),
            revokeObjectURL: jest.fn(),
        });
        const clickSpy = jest
            .spyOn(HTMLAnchorElement.prototype, 'click')
            .mockImplementation(() => undefined);
        renderWithoutBackend(
            <VaultRecoveryCodes
                recoveryCodes={codes}
                continueLabel="Seguir"
                onContinue={jest.fn()}
            />
        );

        fireEvent.click(screen.getByRole('button', { name: 'VAULT_RECOVERY_CODES_DOWNLOAD' }));

        expect(clickSpy).toHaveBeenCalledTimes(1);
        clickSpy.mockRestore();
    });
});
