import '@testing-library/jest-dom';
import { configure } from '@testing-library/react';
import { TextDecoder, TextEncoder } from 'util';

Object.assign(global, { TextDecoder, TextEncoder });

const asyncAssertionTimeoutUnderSuiteLoadMs = 5000;
configure({ asyncUtilTimeout: asyncAssertionTimeoutUnderSuiteLoadMs });

class PointerEventPolyfill extends MouseEvent {
    readonly pointerId: number;
    readonly pointerType: string;

    constructor(type: string, init: PointerEventInit = {}) {
        super(type, init);
        this.pointerId = init.pointerId ?? 1;
        this.pointerType = init.pointerType ?? 'mouse';
    }
}

if (typeof window !== 'undefined') {
    Object.defineProperty(window, 'PointerEvent', {
        configurable: true,
        writable: true,
        value: PointerEventPolyfill,
    });
    Object.assign(Element.prototype, {
        setPointerCapture: () => undefined,
        releasePointerCapture: () => undefined,
        hasPointerCapture: () => false,
    });
}
