import { LanguageSettingsProvider } from '@/shared/test/LanguageSettingsProvider';
import { fireEvent, render, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { DocumentListItem } from '@/service/documents';
import DocumentRow from './DocumentRow';

const baseDocument: DocumentListItem = {
    id: 1,
    name: 'escritura.pdf',
    format: '.pdf',
    parent_path: '/Casa',
    size: 2048,
    modified_at: '2024-03-05T10:00:00Z',
    created_at: '2024-03-05T10:00:00Z',
    starred: false,
    index_state: 'indexed',
};

describe('DocumentRow', () => {
    it('renders without backend and with a partial item', () => {
        expect(() =>
            renderWithoutBackend(
                <ul>
                    <DocumentRow document={{ id: 9 } as DocumentListItem} />
                </ul>
            )
        ).not.toThrow();
    });

    it('shows name, folder and size', () => {
        render(
            <ul>
                <DocumentRow document={baseDocument} />
            </ul>
        );

        expect(screen.getByText('escritura.pdf')).toBeInTheDocument();
        expect(screen.getByText('/Casa')).toBeInTheDocument();
        expect(screen.getByText('2.00 KB')).toBeInTheDocument();
        expect(screen.queryByLabelText('DOCUMENTS_STARRED')).toBeNull();
    });

    it('links the name to the viewer only when an href is given', () => {
        const { rerender } = renderWithoutBackend(
            <ul>
                <DocumentRow document={baseDocument} href="/documents/view/1?from=format%3Dpdf" />
            </ul>
        );

        expect(screen.getByRole('link', { name: 'escritura.pdf' })).toHaveAttribute(
            'href',
            '/documents/view/1?from=format%3Dpdf'
        );

        rerender(
            <ul>
                <DocumentRow document={baseDocument} />
            </ul>
        );
        expect(screen.queryByRole('link', { name: 'escritura.pdf' })).toBeNull();
    });

    it('shows the star only for starred documents', () => {
        renderWithoutBackend(
            <ul>
                <DocumentRow document={{ ...baseDocument, starred: true }} />
            </ul>
        );

        expect(screen.getByLabelText('DOCUMENTS_STARRED')).toBeInTheDocument();
    });
});

describe('DocumentRow with interaction', () => {
    const buildInteraction = () => ({
        isSelected: true,
        isSelectionActive: true,
        onToggleSelection: jest.fn(),
        onToggleStar: jest.fn(),
        onOpenMenu: jest.fn(),
        onContextMenu: jest.fn(),
    });

    it('renders the controls and reports clicks and right click', () => {
        const interaction = buildInteraction();
        render(
            <ul>
                <DocumentRow document={baseDocument} interaction={interaction} />
            </ul>
        );

        expect(screen.getByRole('checkbox')).toBeChecked();
        fireEvent.click(screen.getByRole('button', { name: 'FILES_FAVORITE_ITEM' }));
        fireEvent.click(screen.getByRole('button', { name: 'FILES_ITEM_MENU' }));
        fireEvent.contextMenu(screen.getByRole('listitem'));

        expect(interaction.onToggleStar).toHaveBeenCalledTimes(1);
        expect(interaction.onOpenMenu).toHaveBeenCalledTimes(1);
        expect(interaction.onContextMenu).toHaveBeenCalledTimes(1);
    });

    it('shows the indexing state only when the document is not fully indexed', () => {
        const { rerender } = render(
            <ul>
                <DocumentRow document={{ ...baseDocument, index_state: 'queued' }} />
            </ul>
        );
        expect(screen.getByText('DOCUMENTS_INDEX_STATE_QUEUED')).toBeInTheDocument();

        rerender(
            <ul>
                <DocumentRow document={baseDocument} />
            </ul>
        );
        expect(screen.queryByText('DOCUMENTS_INDEX_STATE_INDEXED')).toBeNull();
    });
});

describe('DocumentRow modified date', () => {
    it('is relative within seven days, in the app language', () => {
        render(
            <LanguageSettingsProvider languageTag="pt-BR">
                <ul>
                    <DocumentRow
                        document={{
                            ...baseDocument,
                            modified_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
                        }}
                    />
                </ul>
            </LanguageSettingsProvider>
        );

        expect(screen.getByText('há 2 horas')).toBeInTheDocument();
    });

    it('is absolute after seven days', () => {
        render(
            <LanguageSettingsProvider languageTag="pt-BR">
                <ul>
                    <DocumentRow document={baseDocument} />
                </ul>
            </LanguageSettingsProvider>
        );

        expect(screen.getByText('5 de mar. de 2024')).toBeInTheDocument();
    });
});
