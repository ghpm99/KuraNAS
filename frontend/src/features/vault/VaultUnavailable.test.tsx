import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultUnavailable from './VaultUnavailable';

describe('VaultUnavailable', () => {
    it('renders the hint even when the server sent no message', () => {
        renderWithoutBackend(<VaultUnavailable onRetry={jest.fn()} />);

        expect(screen.getByText('VAULT_UNAVAILABLE_HINT')).toBeInTheDocument();
    });

    it('shows the server message as-is and retries', () => {
        const onRetry = jest.fn();
        renderWithoutBackend(
            <VaultUnavailable serverMessage="Cofre indisponível" onRetry={onRetry} />
        );

        expect(screen.getByText(/Cofre indisponível/)).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));
        expect(onRetry).toHaveBeenCalledTimes(1);
    });
});
