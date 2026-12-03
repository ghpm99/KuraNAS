import { fireEvent, screen } from '@testing-library/react';
import DuplicateSelectionBar from './DuplicateSelectionBar';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('DuplicateSelectionBar without a backend', () => {
    it('renders the toolbar and triggers clear and delete', () => {
        const onClear = jest.fn();
        const onDelete = jest.fn();
        renderWithoutBackend(
            <DuplicateSelectionBar selectedCount={3} onClear={onClear} onDelete={onDelete} />
        );

        expect(screen.getByRole('toolbar')).toBeInTheDocument();
        expect(screen.getByText('FILES_SELECTION_COUNT')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'FILES_CLEAR_SELECTION' }));
        fireEvent.click(screen.getByRole('button', { name: 'DELETE' }));

        expect(onClear).toHaveBeenCalledTimes(1);
        expect(onDelete).toHaveBeenCalledTimes(1);
    });

    it('mounts with an empty selection', () => {
        renderWithoutBackend(
            <DuplicateSelectionBar
                selectedCount={0}
                onClear={() => undefined}
                onDelete={() => undefined}
            />
        );

        expect(screen.getByRole('toolbar')).toBeInTheDocument();
    });
});
