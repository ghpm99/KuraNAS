import { fireEvent, render, screen } from '@testing-library/react';
import ConfirmDialog from './ConfirmDialog';

const renderDialog = (overrides: Partial<React.ComponentProps<typeof ConfirmDialog>> = {}) => {
    const onCancel = jest.fn();
    const onConfirm = jest.fn();
    render(
        <ConfirmDialog
            isOpen
            title="Dialog title"
            message="Dialog message"
            confirmLabel="Do it"
            onCancel={onCancel}
            onConfirm={onConfirm}
            {...overrides}
        />
    );
    return { onCancel, onConfirm };
};

describe('ConfirmDialog', () => {
    it('renders without any provider or backend mock', () => {
        renderDialog();

        expect(screen.getByText('Dialog title')).toBeTruthy();
        expect(screen.getByText('Dialog message')).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Do it' })).toBeTruthy();
    });

    it('renders nothing when closed', () => {
        renderDialog({ isOpen: false });

        expect(screen.queryByText('Dialog title')).toBeNull();
    });

    it('uses the primary color by default and the error color when destructive', () => {
        const { unmount } = render(
            <ConfirmDialog
                isOpen
                title="t"
                message="m"
                confirmLabel="Confirm"
                onCancel={jest.fn()}
                onConfirm={jest.fn()}
            />
        );
        expect(screen.getByRole('button', { name: 'Confirm' }).className).toContain(
            'MuiButton-colorPrimary'
        );
        unmount();

        renderDialog({ confirmLabel: 'Confirm', isDestructive: true });
        expect(screen.getByRole('button', { name: 'Confirm' }).className).toContain(
            'MuiButton-colorError'
        );
    });

    it('calls the cancel and confirm callbacks', () => {
        const { onCancel, onConfirm } = renderDialog();

        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));
        fireEvent.click(screen.getByRole('button', { name: 'Do it' }));

        expect(onCancel).toHaveBeenCalledTimes(1);
        expect(onConfirm).toHaveBeenCalledTimes(1);
    });

    it('disables both buttons while confirming', () => {
        renderDialog({ isConfirming: true });

        expect(
            (screen.getByRole('button', { name: 'ACTION_CANCEL' }) as HTMLButtonElement).disabled
        ).toBe(true);
        expect((screen.getByRole('button', { name: 'Do it' }) as HTMLButtonElement).disabled).toBe(
            true
        );
    });
});
