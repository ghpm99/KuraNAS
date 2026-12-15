import { render, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import DocumentFailedNotice from './DocumentFailedNotice';

describe('DocumentFailedNotice', () => {
    it('renders without backend', () => {
        expect(() => renderWithoutBackend(<DocumentFailedNotice fileId={5} />)).not.toThrow();
    });

    it('explains the failure, shows the server reason verbatim and offers the original', () => {
        render(<DocumentFailedNotice fileId={5} serverError="Arquivo ilegível" />);

        expect(screen.getByText('DOCUMENTS_VIEWER_FAILED')).toBeInTheDocument();
        expect(screen.getByText('Arquivo ilegível')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'DOCUMENTS_VIEWER_DOWNLOAD' })).toHaveAttribute(
            'href',
            expect.stringMatching(/\/files\/download\/5$/)
        );
    });

    it('shows only the explanation when the server sent no reason', () => {
        render(<DocumentFailedNotice fileId={5} serverError="" />);

        expect(screen.getByRole('alert')).toHaveTextContent(
            /^DOCUMENTS_VIEWER_FAILEDDOCUMENTS_VIEWER_DOWNLOAD$/
        );
    });
});
