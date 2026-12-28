import { act, render, screen } from '@testing-library/react';
import { buildImageLibraryItem } from '../imageLibraryTestFixtures';
import ImageRowsWindow from './ImageRowsWindow';

type ObserverCallback = (entries: { isIntersecting: boolean }[]) => void;

const images = Array.from({ length: 40 }, (_, index) =>
    buildImageLibraryItem({ file_id: index + 1, name: `${index + 1}.jpg`, width: 800, height: 600 })
);

const renderWindow = (isAtGalleryStart: boolean) =>
    render(
        <ImageRowsWindow
            items={images}
            columnCount={2}
            columnWidth={200}
            isAtGalleryStart={isAtGalleryStart}
            renderItem={(image) => <span key={image.file_id}>{image.name}</span>}
        />
    );

describe('ImageRowsWindow', () => {
    const originalObserver = globalThis.IntersectionObserver;
    let observerCallbacks: ObserverCallback[] = [];

    beforeEach(() => {
        observerCallbacks = [];
        globalThis.IntersectionObserver = jest.fn((callback: ObserverCallback) => {
            observerCallbacks.push(callback);
            return { observe: jest.fn(), disconnect: jest.fn(), unobserve: jest.fn() };
        }) as unknown as typeof IntersectionObserver;
    });

    afterEach(() => {
        globalThis.IntersectionObserver = originalObserver;
    });

    it('mounts everything when the browser has no IntersectionObserver', () => {
        // @ts-expect-error simulating an environment without IntersectionObserver
        delete globalThis.IntersectionObserver;
        renderWindow(false);

        expect(screen.getAllByText(/jpg$/)).toHaveLength(40);
    });

    it('mounts only the first rows of the gallery until the rest gets close', () => {
        renderWindow(true);
        expect(screen.getAllByText(/jpg$/)).toHaveLength(24);

        act(() => observerCallbacks[3]!([{ isIntersecting: true }]));
        expect(screen.getAllByText(/jpg$/)).toHaveLength(32);
    });

    it('replaces rows that scrolled away with a block of the same height', () => {
        const { container } = renderWindow(true);
        const firstChunk = container.querySelector<HTMLElement>('[data-image-grid]')!;
        expect(firstChunk.style.height).toBe('');

        act(() => observerCallbacks[0]!([{ isIntersecting: false }]));

        expect(firstChunk).toBeEmptyDOMElement();
        expect(firstChunk.style.height).toBe('630px');
    });
});
