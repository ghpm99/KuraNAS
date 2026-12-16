import { render, screen } from '@testing-library/react';
import TranslationsLoadingGate from './TranslationsLoadingGate';

describe('TranslationsLoadingGate', () => {
    it('renders a spinner without visible text and without any provider', () => {
        render(<TranslationsLoadingGate />);

        expect(screen.getByRole('status')).toBeInTheDocument();
        expect(screen.getByRole('status')).toHaveTextContent('');
        expect(screen.getByLabelText('Carregando...')).toBeInTheDocument();
    });
});
