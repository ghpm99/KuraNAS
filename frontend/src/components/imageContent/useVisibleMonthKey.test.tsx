import { act, fireEvent, render, screen } from '@testing-library/react';
import type { ImageDateGroup } from './imageDateGroups';
import { useVisibleMonthKey } from './useVisibleMonthKey';

const groups: ImageDateGroup[] = ['2026-3', '2026-1', '2024-12'].map((key) => ({
    key,
    label: key,
    items: [],
    totalCount: null,
}));

function Gallery({ shownGroups }: { shownGroups: ImageDateGroup[] }) {
    const { galleryRef, visibleMonthKey } = useVisibleMonthKey(shownGroups);
    return (
        <>
            <output>{visibleMonthKey ?? 'none'}</output>
            <div ref={galleryRef}>
                {shownGroups.map((group) => (
                    <section key={group.key} data-month-key={group.key} data-testid={group.key} />
                ))}
            </div>
        </>
    );
}

const placeSectionsAt = (topsByKey: Record<string, number>) => {
    for (const [monthKey, top] of Object.entries(topsByKey)) {
        screen.getByTestId(monthKey).getBoundingClientRect = () => ({ top }) as DOMRect;
    }
};

const runPendingFrame = () => act(() => jest.advanceTimersByTime(20));

describe('useVisibleMonthKey', () => {
    beforeEach(() => jest.useFakeTimers());
    afterEach(() => jest.useRealTimers());

    it('reports no month for an empty gallery', () => {
        render(<Gallery shownGroups={[]} />);
        runPendingFrame();

        expect(screen.getByRole('status')).toHaveTextContent('none');
    });

    it('follows the month under the reading line while scrolling', () => {
        render(<Gallery shownGroups={groups} />);
        placeSectionsAt({ '2026-3': 400, '2026-1': 900, '2024-12': 1500 });
        runPendingFrame();
        expect(screen.getByRole('status')).toHaveTextContent('2026-3');

        placeSectionsAt({ '2026-3': -900, '2026-1': 100, '2024-12': 700 });
        fireEvent.scroll(window);
        fireEvent.scroll(window);
        runPendingFrame();
        expect(screen.getByRole('status')).toHaveTextContent('2026-1');
    });
});
