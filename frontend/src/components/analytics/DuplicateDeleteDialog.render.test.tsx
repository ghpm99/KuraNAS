import { fireEvent, screen } from '@testing-library/react';
import DuplicateDeleteDialog from './DuplicateDeleteDialog';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

const renderDialog = (overrides: Partial<Parameters<typeof DuplicateDeleteDialog>[0]> = {}) => {
    const onCancel = jest.fn();
    const onConfirm = jest.fn();
    renderWithoutBackend(
        <DuplicateDeleteDialog
            copiesCount={2}
            groupsLeftWithoutCopiesCount={0}
            isDeleting={false}
            onCancel={onCancel}
            onConfirm={onConfirm}
            {...overrides}
        />
    );
    return { onCancel, onConfirm };
};

describe('DuplicateDeleteDialog without a backend', () => {
    it('stays closed when there are no copies to delete', () => {
        renderDialog({ copiesCount: 0 });

        expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    it('confirms right away when no group is left without copies', () => {
        const { onConfirm } = renderDialog();

        expect(screen.getByRole('dialog')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'DELETE' }));

        expect(onConfirm).toHaveBeenCalledTimes(1);
    });

    it('asks for a second confirmation when a group would be left without copies', () => {
        const { onConfirm } = renderDialog({ groupsLeftWithoutCopiesCount: 1 });

        fireEvent.click(screen.getByRole('button', { name: 'DELETE' }));

        expect(onConfirm).not.toHaveBeenCalled();
        expect(screen.getByRole('alert')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_DUPLICATES_DELETE_ANYWAY' }));

        expect(onConfirm).toHaveBeenCalledTimes(1);
    });

    it('cancels through the cancel button', () => {
        const { onCancel } = renderDialog({ copiesCount: 1 });

        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));

        expect(onCancel).toHaveBeenCalledTimes(1);
    });

    it('disables both actions while deleting', () => {
        renderDialog({ isDeleting: true });

        expect(screen.getByRole('button', { name: 'DELETE' })).toBeDisabled();
        expect(screen.getByRole('button', { name: 'ACTION_CANCEL' })).toBeDisabled();
    });
});
