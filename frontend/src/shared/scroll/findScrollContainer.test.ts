import { findScrollContainer } from './findScrollContainer';

const appendChild = (parent: HTMLElement, overflowY = '') => {
    const element = document.createElement('div');
    element.style.overflowY = overflowY;
    parent.appendChild(element);
    return element;
};

describe('findScrollContainer', () => {
    it('returns the nearest scrollable ancestor', () => {
        const outerScroller = appendChild(document.body, 'scroll');
        const innerScroller = appendChild(outerScroller, 'auto');
        const content = appendChild(appendChild(innerScroller));

        expect(findScrollContainer(content)).toBe(innerScroller);
    });

    it('returns null when only the page scrolls', () => {
        expect(findScrollContainer(appendChild(appendChild(document.body)))).toBeNull();
        expect(findScrollContainer(document.createElement('div'))).toBeNull();
    });
});
