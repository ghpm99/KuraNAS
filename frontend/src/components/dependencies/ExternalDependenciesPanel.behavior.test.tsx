import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ExternalDependenciesPanel from './ExternalDependenciesPanel';
import { getExternalDependencies } from '@/service/dependencies';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, params?: Record<string, string>) =>
            params?.version ? `${key} ${params.version}` : key,
    }),
}));

jest.mock('@/service/dependencies', () => ({
    getExternalDependencies: jest.fn(),
}));

const mockedGetDependencies = getExternalDependencies as jest.Mock;

const renderPanel = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <MemoryRouter>
                <ExternalDependenciesPanel />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

describe('components/dependencies/ExternalDependenciesPanel', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('shows installed and missing dependencies with their texts', async () => {
        mockedGetDependencies.mockResolvedValue([
            {
                name: 'ffmpeg',
                installed: true,
                version: '8.0.1-3ubuntu2',
                enables: 'Converte vídeos.',
                unavailable_without: 'Conversão de vídeo.',
            },
            {
                name: 'ytdlp',
                installed: false,
                version: '',
                enables: 'Baixa por URL.',
                unavailable_without: 'Downloads por URL.',
            },
            {
                name: 'ollama',
                installed: false,
                version: '',
                enables: 'IA local.',
                unavailable_without: 'Busca de imagens.',
            },
            {
                name: 'other',
                installed: true,
                version: '1.0',
                enables: 'Outra coisa.',
                unavailable_without: 'Nada.',
            },
        ]);

        renderPanel();

        expect(await screen.findByText('DEPENDENCY_NAME_FFMPEG')).toBeInTheDocument();
        expect(screen.getByText('DEPENDENCY_NAME_YTDLP')).toBeInTheDocument();
        expect(screen.getByText('DEPENDENCY_NAME_OLLAMA')).toBeInTheDocument();
        expect(screen.getByText('other')).toBeInTheDocument();
        expect(screen.getByText('DEPENDENCY_VERSION 8.0.1-3ubuntu2')).toBeInTheDocument();
        expect(screen.getByText('Converte vídeos.')).toBeInTheDocument();
        expect(screen.getAllByText('DEPENDENCY_INSTALLED')).toHaveLength(2);
        expect(screen.getAllByText('DEPENDENCY_NOT_INSTALLED')).toHaveLength(2);
        expect(screen.queryByText('Conversão de vídeo.')).not.toBeInTheDocument();
        expect(screen.getByText('Downloads por URL.')).toBeInTheDocument();
        expect(screen.getByText('Busca de imagens.')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'DEPENDENCY_CONFIGURE_YTDLP' })).toHaveAttribute(
            'href',
            '/settings#yt-dlp'
        );
        expect(screen.getByRole('link', { name: 'DEPENDENCY_CONFIGURE_OLLAMA' })).toHaveAttribute(
            'href',
            '/settings#ai-providers'
        );
    });

    it('shows the empty text for an empty list', async () => {
        mockedGetDependencies.mockResolvedValue([]);

        renderPanel();

        expect(await screen.findByText('DEPENDENCY_LIST_EMPTY')).toBeInTheDocument();
    });

    it('shows the server message on error and refetches on retry', async () => {
        mockedGetDependencies.mockRejectedValueOnce({
            response: { data: { error: 'Servidor indisponível' } },
        });
        mockedGetDependencies.mockResolvedValueOnce([]);

        renderPanel();

        expect(await screen.findByText('Servidor indisponível')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        expect(await screen.findByText('DEPENDENCY_LIST_EMPTY')).toBeInTheDocument();
        expect(mockedGetDependencies).toHaveBeenCalledTimes(2);
    });
});
