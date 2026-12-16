import { LanguageSettingsProvider } from '@/shared/test/LanguageSettingsProvider';
import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import DocumentCard from './DocumentCard';

const document = {
    id: 1,
    name: 'relatorio.pdf',
    parent_path: '/docs',
    format: 'pdf',
    size: 10,
    modified_at: '2024-01-01T00:00:00Z',
    starred: true,
} as never;

describe('DocumentCard', () => {
    it('renders name, folder and star', () => {
        renderWithoutBackend(<DocumentCard document={document} />);

        expect(screen.getByText('relatorio.pdf')).toBeInTheDocument();
        expect(screen.getByText('/docs')).toBeInTheDocument();
        expect(screen.getByLabelText('DOCUMENTS_STARRED')).toBeInTheDocument();
    });

    it('links the name to the viewer when an href is given', () => {
        renderWithoutBackend(
            <DocumentCard document={document} href="/documents/view/1?from=format%3Dpdf" />
        );

        expect(screen.getByRole('link', { name: 'relatorio.pdf' })).toHaveAttribute(
            'href',
            '/documents/view/1?from=format%3Dpdf'
        );
    });

    it('omits the star when not starred', () => {
        renderWithoutBackend(
            <DocumentCard document={{ ...(document as object), starred: false } as never} />
        );

        expect(screen.queryByLabelText('DOCUMENTS_STARRED')).toBeNull();
    });
});

describe('DocumentCard with interaction', () => {
    it('renders the controls and reports clicks and right click', () => {
        const interaction = {
            isSelected: false,
            isSelectionActive: false,
            onToggleSelection: jest.fn(),
            onToggleStar: jest.fn(),
            onOpenMenu: jest.fn(),
            onContextMenu: jest.fn(),
        };
        renderWithoutBackend(
            <ul>
                <DocumentCard document={document} interaction={interaction} />
            </ul>
        );

        fireEvent.click(screen.getByRole('checkbox'));
        fireEvent.click(screen.getByRole('button', { name: 'FILES_UNFAVORITE_ITEM' }));
        fireEvent.click(screen.getByRole('button', { name: 'FILES_ITEM_MENU' }));
        fireEvent.contextMenu(screen.getByRole('listitem'));

        expect(interaction.onToggleSelection).toHaveBeenCalledTimes(1);
        expect(interaction.onToggleStar).toHaveBeenCalledTimes(1);
        expect(interaction.onOpenMenu).toHaveBeenCalledTimes(1);
        expect(interaction.onContextMenu).toHaveBeenCalledTimes(1);
    });

    it('shows the indexing state only when the document is not fully indexed', () => {
        const { rerender } = renderWithoutBackend(
            <ul>
                <DocumentCard
                    document={{ ...(document as object), index_state: 'queued' } as never}
                />
            </ul>
        );
        expect(screen.getByText('DOCUMENTS_INDEX_STATE_QUEUED')).toBeInTheDocument();

        rerender(
            <ul>
                <DocumentCard
                    document={{ ...(document as object), index_state: 'indexed' } as never}
                />
            </ul>
        );
        expect(screen.queryByText('DOCUMENTS_INDEX_STATE_INDEXED')).toBeNull();
    });
});

describe('DocumentCard modified date', () => {
    it('is relative within seven days and absolute after', () => {
        const oldDocument = { ...(document as object), modified_at: '2024-01-15T12:00:00Z' };
        const recentDocument = {
            ...(document as object),
            id: 2,
            modified_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
        };
        renderWithoutBackend(
            <LanguageSettingsProvider languageTag="pt-BR">
                <ul>
                    <DocumentCard document={oldDocument as never} />
                    <DocumentCard document={recentDocument as never} />
                </ul>
            </LanguageSettingsProvider>
        );

        expect(screen.getByText('15 de jan. de 2024')).toBeInTheDocument();
        expect(screen.getByText('há 2 horas')).toBeInTheDocument();
    });
});
