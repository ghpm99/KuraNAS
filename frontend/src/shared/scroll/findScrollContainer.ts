const scrollableOverflow = /auto|scroll|overlay/;

/**
 * Nearest ancestor that scrolls vertically, or null when the page itself does.
 * An IntersectionObserver only honors its rootMargin on that container.
 */
export const findScrollContainer = (element: HTMLElement): HTMLElement | null => {
    let ancestor = element.parentElement;
    while (ancestor && ancestor !== document.body && ancestor !== document.documentElement) {
        if (scrollableOverflow.test(window.getComputedStyle(ancestor).overflowY)) {
            return ancestor;
        }
        ancestor = ancestor.parentElement;
    }
    return null;
};
