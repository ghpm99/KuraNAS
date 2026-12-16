import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultNotConfigured from './VaultNotConfigured';

describe('VaultNotConfigured', () => {
    it('renders the explanation and the VAULT_KEY backup warning without a backend', () => {
        renderWithoutBackend(<VaultNotConfigured onStartSetup={jest.fn()} />);

        expect(screen.getByText('VAULT_NOT_CONFIGURED_DESCRIPTION')).toBeInTheDocument();
        expect(screen.getByText('VAULT_KEY_BACKUP_WARNING')).toBeInTheDocument();
    });

    it('starts the setup from the primary action', () => {
        const onStartSetup = jest.fn();
        renderWithoutBackend(<VaultNotConfigured onStartSetup={onStartSetup} />);

        fireEvent.click(screen.getByRole('button', { name: 'VAULT_SETUP_START' }));

        expect(onStartSetup).toHaveBeenCalledTimes(1);
    });
});
