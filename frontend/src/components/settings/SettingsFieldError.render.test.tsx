import { render, screen } from '@testing-library/react';
import SettingsFieldError from './SettingsFieldError';

describe('SettingsFieldError without mocks', () => {
    it('renders nothing when the field was not refused', () => {
        const { container } = render(<SettingsFieldError />);

        expect(container).toBeEmptyDOMElement();
    });

    it('shows the server message as it came', () => {
        render(<SettingsFieldError message="Cor de destaque inválida" />);

        expect(screen.getByText('Cor de destaque inválida')).toBeInTheDocument();
    });
});
