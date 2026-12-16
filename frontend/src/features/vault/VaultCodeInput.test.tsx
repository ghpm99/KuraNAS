import { fireEvent, render, screen } from '@testing-library/react';
import VaultCodeInput from './VaultCodeInput';

describe('VaultCodeInput', () => {
    it('renders focused and empty without any backend', () => {
        render(<VaultCodeInput label="Código" onComplete={jest.fn()} />);

        const input = screen.getByLabelText('Código');
        expect(input).toHaveValue('');
        expect(input).toHaveFocus();
    });

    it('submits as soon as the sixth digit is typed', () => {
        const onComplete = jest.fn();
        render(<VaultCodeInput label="Código" onComplete={onComplete} />);

        const input = screen.getByLabelText('Código');
        fireEvent.change(input, { target: { value: '12345' } });
        expect(onComplete).not.toHaveBeenCalled();
        fireEvent.change(input, { target: { value: '123456' } });

        expect(onComplete).toHaveBeenCalledWith('123456');
    });

    it('keeps only digits when pasting', () => {
        const onComplete = jest.fn();
        render(<VaultCodeInput label="Código" onComplete={onComplete} />);

        fireEvent.change(screen.getByLabelText('Código'), { target: { value: '12 34-56' } });

        expect(onComplete).toHaveBeenCalledWith('123456');
    });
});
