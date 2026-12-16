import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultRecoveryCodeForm from './VaultRecoveryCodeForm';

describe('VaultRecoveryCodeForm', () => {
    it('renders with the submit disabled and no backend', () => {
        renderWithoutBackend(<VaultRecoveryCodeForm isDisabled={false} onSubmit={jest.fn()} />);

        expect(screen.getByLabelText('VAULT_RECOVERY_CODE_LABEL')).toHaveFocus();
        expect(screen.getByRole('button', { name: 'VAULT_UNLOCK_ACTION' })).toBeDisabled();
    });

    it('submits the trimmed recovery code', () => {
        const onSubmit = jest.fn();
        renderWithoutBackend(<VaultRecoveryCodeForm isDisabled={false} onSubmit={onSubmit} />);

        fireEvent.change(screen.getByLabelText('VAULT_RECOVERY_CODE_LABEL'), {
            target: { value: ' aaaa-bbbb ' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_UNLOCK_ACTION' }));

        expect(onSubmit).toHaveBeenCalledWith('aaaa-bbbb');
    });
});
