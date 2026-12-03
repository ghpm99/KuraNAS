import { fireEvent, screen } from '@testing-library/react';
import DuplicateGroupCard from './DuplicateGroupCard';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { ItemSelection } from '@/shared/selection/useItemSelection';
import type { DuplicateCopy, DuplicateGroupDetail } from '@/types/analytics';

const buildSelection = (): ItemSelection<DuplicateCopy> => ({
    selectedItems: [],
    selectedCount: 0,
    hasSelection: false,
    isSelected: () => false,
    toggle: jest.fn(),
    selectRange: jest.fn(),
    selectAll: jest.fn(),
    select: jest.fn(),
    deselect: jest.fn(),
    clear: jest.fn(),
});

const buildGroup = (files: DuplicateCopy[]): DuplicateGroupDetail => ({
    signature: 'sig-1',
    copies: files.length,
    size_bytes: 2048,
    reclaimable_size: 1024,
    paths: files.map((copy) => copy.path),
    files,
});

const photoCopy: DuplicateCopy = {
    id: 1,
    path: '/photos/a.jpg',
    updated_at: '2026-01-01T00:00:00Z',
    tier: 'cold',
};

const renderCard = (group: DuplicateGroupDetail, onDeleteCopy = jest.fn()) =>
    renderWithoutBackend(
        <ul>
            <DuplicateGroupCard
                group={group}
                selection={buildSelection()}
                onDeleteCopy={onDeleteCopy}
            />
        </ul>
    );

describe('DuplicateGroupCard without a backend', () => {
    it('starts collapsed and expands to show the copies', () => {
        renderCard(buildGroup([photoCopy]));

        const toggle = screen.getByRole('button', { name: /ANALYTICS_DUPLICATES_GROUP_SUMMARY/ });
        expect(toggle).toHaveAttribute('aria-expanded', 'false');
        expect(screen.queryByRole('link', { name: '/photos/a.jpg' })).not.toBeInTheDocument();

        fireEvent.click(toggle);

        expect(toggle).toHaveAttribute('aria-expanded', 'true');
        expect(screen.getByRole('link', { name: '/photos/a.jpg' })).toBeInTheDocument();
        expect(screen.getByText('FILE_TIER_COLD')).toBeInTheDocument();
    });

    it('reports the copy chosen for deletion', () => {
        const onDeleteCopy = jest.fn();
        renderCard(buildGroup([photoCopy]), onDeleteCopy);

        fireEvent.click(screen.getByRole('button', { name: /ANALYTICS_DUPLICATES_GROUP_SUMMARY/ }));
        fireEvent.click(screen.getByRole('button', { name: /ANALYTICS_DUPLICATES_DELETE_COPY/ }));

        expect(onDeleteCopy).toHaveBeenCalledWith(photoCopy);
    });

    it('expands a group whose file list is absent without crashing', () => {
        const groupWithoutFiles = {
            ...buildGroup([]),
            files: undefined,
        } as unknown as DuplicateGroupDetail;
        renderCard(groupWithoutFiles);

        fireEvent.click(screen.getByRole('button', { name: /ANALYTICS_DUPLICATES_GROUP_SUMMARY/ }));

        expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
    });

    it('omits the tier chip for an unknown tier', () => {
        renderCard(buildGroup([{ ...photoCopy, tier: 'archive' }]));

        fireEvent.click(screen.getByRole('button', { name: /ANALYTICS_DUPLICATES_GROUP_SUMMARY/ }));

        expect(screen.queryByText('FILE_TIER_HOT')).not.toBeInTheDocument();
        expect(screen.queryByText('FILE_TIER_COLD')).not.toBeInTheDocument();
    });
});
