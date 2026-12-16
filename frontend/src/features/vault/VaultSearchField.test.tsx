import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultSearchField from './VaultSearchField';

describe('VaultSearchField', () => {
    it('renders empty with no backend', () => {
        renderWithoutBackend(<VaultSearchField value="" onChange={jest.fn()} />);

        expect(screen.getByLabelText('VAULT_SEARCH_PLACEHOLDER')).toHaveValue('');
    });

    it('reports what is typed', () => {
        const onChange = jest.fn();
        renderWithoutBackend(<VaultSearchField value="" onChange={onChange} />);

        fireEvent.change(screen.getByLabelText('VAULT_SEARCH_PLACEHOLDER'), {
            target: { value: 'banco' },
        });

        expect(onChange).toHaveBeenCalledWith('banco');
    });
});
