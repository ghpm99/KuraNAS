import { act, render, screen } from '@testing-library/react';
import { useGridColumns } from './useGridColumns';

function GridHarness({ tracks }: { tracks: string }) {
    const { gridContainerRef, columnCount, columnWidth } = useGridColumns();
    return (
        <div ref={gridContainerRef}>
            <output>{`${columnCount}x${columnWidth}`}</output>
            <div data-image-grid data-testid="grid" style={{ gridTemplateColumns: tracks }} />
        </div>
    );
}

describe('useGridColumns', () => {
    const originalObserver = globalThis.ResizeObserver;

    afterEach(() => {
        globalThis.ResizeObserver = originalObserver;
    });

    it('falls back to the desktop layout when the browser reports no columns', () => {
        render(<GridHarness tracks="" />);

        expect(screen.getByRole('status')).toHaveTextContent('5x240');
    });

    it('follows the stylesheet columns when the gallery is resized', () => {
        let notifyResize = () => undefined as void;
        globalThis.ResizeObserver = jest.fn((callback: () => void) => {
            notifyResize = callback;
            return { observe: jest.fn(), disconnect: jest.fn(), unobserve: jest.fn() };
        }) as unknown as typeof ResizeObserver;
        render(<GridHarness tracks="300px 300px 300px" />);
        expect(screen.getByRole('status')).toHaveTextContent('3x300');

        screen.getByTestId('grid').style.gridTemplateColumns = '170px 170px';
        act(() => notifyResize());

        expect(screen.getByRole('status')).toHaveTextContent('2x170');
    });
});
