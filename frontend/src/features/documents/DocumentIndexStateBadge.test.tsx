import { render, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import DocumentIndexStateBadge from './DocumentIndexStateBadge';

describe('DocumentIndexStateBadge', () => {
    it('renders without backend and without a state', () => {
        expect(() => renderWithoutBackend(<DocumentIndexStateBadge />)).not.toThrow();
    });

    it('stays hidden for indexed and unknown states', () => {
        const { container, rerender } = render(<DocumentIndexStateBadge indexState="indexed" />);
        expect(container).toBeEmptyDOMElement();

        rerender(<DocumentIndexStateBadge indexState="unheard_of" />);
        expect(container).toBeEmptyDOMElement();
    });

    it.each([
        ['partial', 'DOCUMENTS_INDEX_STATE_PARTIAL'],
        ['name_only', 'DOCUMENTS_INDEX_STATE_NAME_ONLY'],
        ['queued', 'DOCUMENTS_INDEX_STATE_QUEUED'],
        ['failed', 'DOCUMENTS_INDEX_STATE_FAILED'],
    ])('labels the %s state', (indexState, labelKey) => {
        render(<DocumentIndexStateBadge indexState={indexState} />);
        expect(screen.getByText(labelKey)).toBeInTheDocument();
    });
});
