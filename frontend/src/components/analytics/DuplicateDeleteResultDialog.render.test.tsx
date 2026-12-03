import { fireEvent, screen } from '@testing-library/react';
import DuplicateDeleteResultDialog from './DuplicateDeleteResultDialog';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('DuplicateDeleteResultDialog without a backend', () => {
    it('stays closed without an outcome', () => {
        renderWithoutBackend(
            <DuplicateDeleteResultDialog outcome={null} onClose={() => undefined} />
        );

        expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    it('shows only the trashed summary when there are no failures', () => {
        renderWithoutBackend(
            <DuplicateDeleteResultDialog
                outcome={{ trashedCount: 0, failures: [] }}
                onClose={() => undefined}
            />
        );

        expect(screen.getByRole('dialog')).toBeInTheDocument();
        expect(screen.getByText('ANALYTICS_DUPLICATES_RESULT_TRASHED')).toBeInTheDocument();
        expect(screen.queryByRole('list')).not.toBeInTheDocument();
    });

    it('lists each failed copy and closes through the close button', () => {
        const onClose = jest.fn();
        renderWithoutBackend(
            <DuplicateDeleteResultDialog
                outcome={{
                    trashedCount: 1,
                    failures: [
                        {
                            copy: {
                                id: 7,
                                path: '/photos/a.jpg',
                                updated_at: '2026-01-01T00:00:00Z',
                                tier: 'hot',
                            },
                            message: 'busy',
                        },
                    ],
                }}
                onClose={onClose}
            />
        );

        expect(screen.getByText('ANALYTICS_DUPLICATES_RESULT_FAILED')).toBeInTheDocument();
        expect(screen.getAllByRole('listitem')).toHaveLength(1);

        fireEvent.click(screen.getByRole('button', { name: 'CLOSE' }));

        expect(onClose).toHaveBeenCalledTimes(1);
    });
});
