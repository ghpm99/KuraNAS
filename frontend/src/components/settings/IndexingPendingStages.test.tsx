import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import IndexingPendingStages from './IndexingPendingStages';
import { apiBase } from '@/service';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const renderPendingStages = () =>
    render(
        <QueryClientProvider client={new QueryClient()}>
            <IndexingPendingStages />
        </QueryClientProvider>
    );

describe('components/settings/IndexingPendingStages', () => {
    afterEach(() => jest.restoreAllMocks());

    it('renders without a mocked backend and shows a recoverable error', async () => {
        renderPendingStages();

        expect(screen.getByText('SETTINGS_INDEXING_PENDING_LOADING')).toBeInTheDocument();
        expect(await screen.findByText('SETTINGS_INDEXING_PENDING_ERROR')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'SETTINGS_INDEXING_RETRY' })).toBeInTheDocument();
    });

    it('lists the four stages with their pending counts', async () => {
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({
            data: { checksum: 3, metadata: 2, thumbnail: 1, document_text: 5 },
        });
        renderPendingStages();

        expect(
            await screen.findByText('SETTINGS_INDEXING_PENDING_CHECKSUM: 3')
        ).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_INDEXING_PENDING_METADATA: 2')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_INDEXING_PENDING_THUMBNAIL: 1')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_INDEXING_PENDING_DOCUMENT_TEXT: 5')).toBeInTheDocument();
        expect(getSpy).toHaveBeenCalledWith('/indexing/pending-stages');
    });

    it('shows the backend message on failure and refetches on retry', async () => {
        jest.spyOn(apiBase, 'get')
            .mockRejectedValueOnce({ response: { data: { error: 'consulta falhou' } } })
            .mockResolvedValue({ data: { checksum: 9 } });
        renderPendingStages();

        expect(await screen.findByText('consulta falhou')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_INDEXING_RETRY' }));

        expect(
            await screen.findByText('SETTINGS_INDEXING_PENDING_CHECKSUM: 9')
        ).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_INDEXING_PENDING_METADATA: 0')).toBeInTheDocument();
    });
});
