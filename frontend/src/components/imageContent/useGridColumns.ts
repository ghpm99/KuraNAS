import { useLayoutEffect, useRef, useState } from 'react';

type GridColumns = { columnCount: number; columnWidth: number };

const defaultGridColumns: GridColumns = { columnCount: 5, columnWidth: 240 };

const readGridColumns = (gridContainer: HTMLElement): GridColumns => {
    const grid = gridContainer.querySelector<HTMLElement>('[data-image-grid]');
    const columnWidths = grid
        ? window
              .getComputedStyle(grid)
              .gridTemplateColumns.split(' ')
              .map(Number.parseFloat)
              .filter((width) => width > 0)
        : [];
    return columnWidths[0]
        ? { columnCount: columnWidths.length, columnWidth: columnWidths[0] }
        : defaultGridColumns;
};

/** Tracks how many columns the stylesheet gives the gallery and how wide they are. */
export const useGridColumns = () => {
    const gridContainerRef = useRef<HTMLDivElement>(null);
    const [gridColumns, setGridColumns] = useState(defaultGridColumns);

    useLayoutEffect(() => {
        const gridContainer = gridContainerRef.current;
        if (!gridContainer) {
            return;
        }
        const updateGridColumns = () => {
            const measuredColumns = readGridColumns(gridContainer);
            setGridColumns((currentColumns) =>
                currentColumns.columnCount === measuredColumns.columnCount &&
                currentColumns.columnWidth === measuredColumns.columnWidth
                    ? currentColumns
                    : measuredColumns
            );
        };
        updateGridColumns();
        if (typeof ResizeObserver === 'undefined') {
            return;
        }
        const resizeObserver = new ResizeObserver(updateGridColumns);
        resizeObserver.observe(gridContainer);
        return () => resizeObserver.disconnect();
    }, []);

    return { gridContainerRef, ...gridColumns };
};
