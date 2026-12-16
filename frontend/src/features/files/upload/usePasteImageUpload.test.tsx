import { render } from '@testing-library/react';
import usePasteImageUpload from './usePasteImageUpload';

const Probe = ({ uploadEntries }: { uploadEntries: jest.Mock }) => {
    usePasteImageUpload(uploadEntries);
    return (
        <div>
            <input aria-label="field" />
            <textarea aria-label="area" />
            <div data-testid="editable" contentEditable suppressContentEditableWarning>
                <span data-testid="inner">text</span>
            </div>
            <span data-testid="plain">plain</span>
        </div>
    );
};

const paste = (target: Element | Document, files: File[], types = ['Files']) => {
    const event = new Event('paste', { bubbles: true, cancelable: true }) as Event & {
        clipboardData: unknown;
    };
    event.clipboardData = { files, items: [], types };
    target.dispatchEvent(event);
    return event;
};

const png = () => new File(['x'], 'image.png', { type: 'image/png' });

describe('usePasteImageUpload', () => {
    it('uploads pasted images and prevents the default paste', () => {
        const uploadEntries = jest.fn();
        render(<Probe uploadEntries={uploadEntries} />);

        const event = paste(document.body, [png()]);

        expect(uploadEntries).toHaveBeenCalledTimes(1);
        expect(uploadEntries.mock.calls[0][0]).toHaveLength(1);
        expect(event.defaultPrevented).toBe(true);
    });

    it.each([
        ['field', 'input'],
        ['area', 'textarea'],
    ])('ignores pastes into the %s', (label) => {
        const uploadEntries = jest.fn();
        const { getByLabelText } = render(<Probe uploadEntries={uploadEntries} />);

        const event = paste(getByLabelText(label), [png()]);

        expect(uploadEntries).not.toHaveBeenCalled();
        expect(event.defaultPrevented).toBe(false);
    });

    it('ignores pastes into contentEditable regions', () => {
        const uploadEntries = jest.fn();
        const { getByTestId } = render(<Probe uploadEntries={uploadEntries} />);

        const event = paste(getByTestId('inner'), [png()]);

        expect(uploadEntries).not.toHaveBeenCalled();
        expect(event.defaultPrevented).toBe(false);
    });

    it('ignores pastes without images', () => {
        const uploadEntries = jest.fn();
        render(<Probe uploadEntries={uploadEntries} />);

        const event = paste(document.body, [new File(['x'], 'a.txt', { type: 'text/plain' })]);

        expect(uploadEntries).not.toHaveBeenCalled();
        expect(event.defaultPrevented).toBe(false);
    });

    it('stops listening after unmount', () => {
        const uploadEntries = jest.fn();
        const { unmount } = render(<Probe uploadEntries={uploadEntries} />);
        unmount();

        paste(document.body, [png()]);

        expect(uploadEntries).not.toHaveBeenCalled();
    });
});
