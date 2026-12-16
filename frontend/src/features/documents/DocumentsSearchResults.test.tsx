import { LanguageSettingsProvider } from '@/shared/test/LanguageSettingsProvider';
import { fireEvent, render, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { expectRendersWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { DocumentSearchResult } from '@/service/documents';
import DocumentsSearchResults from './DocumentsSearchResults';

const buildResult = (overrides: Partial<DocumentSearchResult> = {}): DocumentSearchResult => ({
    file_id: 7,
    name: 'contrato.pdf',
    path: '/docs/contrato.pdf',
    parent_path: '/docs',
    format: 'pdf',
    size: 2048,
    updated_at: '2026-03-01T10:00:00Z',
    snippet: 'cláusula de rescisão do contrato',
    page: 3,
    ...overrides,
});

const renderInRouter = (ui: ReactNode) => render(<MemoryRouter>{ui}</MemoryRouter>);

const buildHref = (fileId: number, pageNumber?: number) =>
    pageNumber === undefined
        ? `/documents/view/${fileId}`
        : `/documents/view/${fileId}?page=${pageNumber}`;

describe('DocumentsSearchResults', () => {
    it('renders without props and without a backend', () => {
        expectRendersWithoutBackend(
            <DocumentsSearchResults query="" results={[]} buildResultHref={buildHref} />
        );
    });

    it('highlights the name and the snippet and labels the page', () => {
        renderInRouter(
            <DocumentsSearchResults
                query="contrato"
                results={[buildResult()]}
                buildResultHref={buildHref}
            />
        );

        const highlighted = screen.getAllByText('contrato', { selector: 'mark' });
        expect(highlighted).toHaveLength(2);
        expect(screen.getByText(/cláusula de rescisão do/)).toBeInTheDocument();
        expect(screen.getByText('DOCUMENTS_SEARCH_PAGE')).toBeInTheDocument();
        expect(screen.getByText(/\/docs/)).toBeInTheDocument();
    });

    it('omits snippet and page label when the hit came from the name', () => {
        renderInRouter(
            <DocumentsSearchResults
                query="contrato"
                results={[buildResult({ snippet: '', page: null })]}
                buildResultHref={buildHref}
            />
        );

        expect(screen.queryByText('DOCUMENTS_SEARCH_PAGE')).toBeNull();
        expect(screen.queryByText(/rescisão/)).toBeNull();
    });

    it('links each result to the viewer, with its page when it has one', () => {
        renderInRouter(
            <DocumentsSearchResults
                query="contrato"
                results={[buildResult(), buildResult({ file_id: 8, name: 'b.txt', page: null })]}
                buildResultHref={buildHref}
            />
        );

        const [pagedLink, plainLink] = screen.getAllByRole('link');
        expect(pagedLink).toHaveAttribute('href', '/documents/view/7?page=3');
        expect(plainLink).toHaveAttribute('href', '/documents/view/8');
    });

    it('navigates to the viewer on a plain click', () => {
        render(
            <MemoryRouter initialEntries={['/documents']}>
                <Routes>
                    <Route
                        path="/documents"
                        element={
                            <DocumentsSearchResults
                                query="contrato"
                                results={[buildResult()]}
                                buildResultHref={buildHref}
                            />
                        }
                    />
                    <Route path="/documents/view/:fileId" element={<p>viewer screen</p>} />
                </Routes>
            </MemoryRouter>
        );

        fireEvent.click(screen.getByRole('link'));

        expect(screen.getByText('viewer screen')).toBeInTheDocument();
    });
});

describe('DocumentsSearchResults with interaction', () => {
    it('renders selection and menu controls without opening the document', () => {
        const interaction = {
            isSelected: true,
            isSelectionActive: true,
            onToggleSelection: jest.fn(),
            onToggleStar: jest.fn(),
            onOpenMenu: jest.fn(),
            onContextMenu: jest.fn(),
        };
        renderInRouter(
            <DocumentsSearchResults
                query="contrato"
                results={[buildResult()]}
                buildResultHref={buildHref}
                getInteraction={() => interaction}
            />
        );

        fireEvent.click(screen.getByRole('checkbox'));
        const menuButton = screen.getByRole('button', { name: 'FILES_ITEM_MENU' });
        fireEvent.click(menuButton);
        fireEvent.contextMenu(screen.getByRole('listitem'));

        expect(interaction.onToggleSelection).toHaveBeenCalledTimes(1);
        expect(interaction.onOpenMenu).toHaveBeenCalledTimes(1);
        expect(interaction.onContextMenu).toHaveBeenCalledTimes(1);
        expect(screen.getByRole('link').contains(menuButton)).toBe(false);
    });
});

describe('DocumentsSearchResults star and format icon', () => {
    const interactionWith = (onToggleStar: () => void) => ({
        isSelected: false,
        isSelectionActive: false,
        onToggleSelection: jest.fn(),
        onToggleStar,
        onOpenMenu: jest.fn(),
        onContextMenu: jest.fn(),
    });

    it('shows the star pressed for a starred result and toggles it outside the link', () => {
        const onToggleStar = jest.fn();
        renderInRouter(
            <DocumentsSearchResults
                query=""
                results={[buildResult({ starred: true })]}
                buildResultHref={buildHref}
                getInteraction={() => interactionWith(onToggleStar)}
            />
        );

        const starButton = screen.getByRole('button', { name: 'FILES_UNFAVORITE_ITEM' });
        expect(starButton).toHaveAttribute('aria-pressed', 'true');
        expect(screen.getByRole('link').contains(starButton)).toBe(false);
        fireEvent.click(starButton);
        expect(onToggleStar).toHaveBeenCalledTimes(1);
    });

    it('treats a result without starred as not starred', () => {
        renderInRouter(
            <DocumentsSearchResults
                query=""
                results={[buildResult()]}
                buildResultHref={buildHref}
                getInteraction={() => interactionWith(jest.fn())}
            />
        );

        expect(screen.getByRole('button', { name: 'FILES_FAVORITE_ITEM' })).toHaveAttribute(
            'aria-pressed',
            'false'
        );
    });

    it('uses the icon of each format', () => {
        const { container } = renderInRouter(
            <DocumentsSearchResults
                query=""
                results={[
                    buildResult({ file_id: 1, format: '.pdf' }),
                    buildResult({ file_id: 2, format: '.xlsx' }),
                    buildResult({ file_id: 3, format: '.pptx' }),
                ]}
                buildResultHref={buildHref}
            />
        );

        expect(container.querySelector('.lucide-file-text')).not.toBeNull();
        expect(container.querySelector('.lucide-file-spreadsheet')).not.toBeNull();
        expect(container.querySelector('.lucide-presentation')).not.toBeNull();
    });
});

describe('DocumentsSearchResults modified date', () => {
    it('shows the update date relative within seven days and absolute after', () => {
        renderInRouter(
            <LanguageSettingsProvider languageTag="pt-BR">
                <DocumentsSearchResults
                    query=""
                    results={[
                        buildResult(),
                        buildResult({
                            file_id: 8,
                            updated_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
                        }),
                    ]}
                    buildResultHref={buildHref}
                />
            </LanguageSettingsProvider>
        );

        expect(screen.getByText(/1 de mar\. de 2026/)).toBeInTheDocument();
        expect(screen.getByText(/há 2 horas/)).toBeInTheDocument();
    });

    it('omits the date when the result has none', () => {
        renderInRouter(
            <LanguageSettingsProvider languageTag="pt-BR">
                <DocumentsSearchResults
                    query=""
                    results={[buildResult({ updated_at: '' })]}
                    buildResultHref={buildHref}
                />
            </LanguageSettingsProvider>
        );

        expect(screen.getByText('/docs · 2,00 KB')).toBeInTheDocument();
    });
});
