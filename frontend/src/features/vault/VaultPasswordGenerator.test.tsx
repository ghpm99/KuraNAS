import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultPasswordGenerator from './VaultPasswordGenerator';

const readGeneratedPassword = () =>
    screen.getByTestId('vault-generated-password').textContent ?? '';

describe('VaultPasswordGenerator', () => {
    it('renders a 20 character password with symbols by default, with no backend', () => {
        renderWithoutBackend(<VaultPasswordGenerator onUsePassword={jest.fn()} />);

        expect(readGeneratedPassword()).toHaveLength(20);
        expect(readGeneratedPassword()).toMatch(/[^A-Za-z0-9]/);
    });

    it('drops symbols when the switch is turned off', () => {
        renderWithoutBackend(<VaultPasswordGenerator onUsePassword={jest.fn()} />);

        fireEvent.click(screen.getByRole('switch', { name: 'VAULT_GENERATOR_SYMBOLS' }));

        expect(readGeneratedPassword()).not.toMatch(/[^A-Za-z0-9]/);
    });

    it('changes the length with the slider within 8 and 64', () => {
        renderWithoutBackend(<VaultPasswordGenerator onUsePassword={jest.fn()} />);

        const slider = screen.getByRole('slider');
        expect(slider).toHaveAttribute('aria-valuemin', '8');
        expect(slider).toHaveAttribute('aria-valuemax', '64');
        fireEvent.change(slider, { target: { value: 40 } });

        expect(readGeneratedPassword()).toHaveLength(40);
    });

    it('hands the generated password to the caller', () => {
        const onUsePassword = jest.fn();
        renderWithoutBackend(<VaultPasswordGenerator onUsePassword={onUsePassword} />);

        const displayedPassword = readGeneratedPassword();
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_GENERATOR_USE' }));

        expect(onUsePassword).toHaveBeenCalledWith(displayedPassword);
    });

    it('generates another password on demand', () => {
        renderWithoutBackend(<VaultPasswordGenerator onUsePassword={jest.fn()} />);

        const firstPassword = readGeneratedPassword();
        fireEvent.click(screen.getByRole('button', { name: 'VAULT_GENERATOR_AGAIN' }));

        expect(readGeneratedPassword()).not.toBe(firstPassword);
    });
});
