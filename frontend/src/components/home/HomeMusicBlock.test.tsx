import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AxiosError } from 'axios';
import { MemoryRouter } from 'react-router-dom';
import HomeMusicBlock from './HomeMusicBlock';

jest.mock('@/features/music/providers/GlobalMusicProvider', () => ({
    useOptionalGlobalMusic: () => undefined,
}));
jest.mock('@/service/index', () => ({ apiBase: { get: jest.fn() } }));

const renderBlock = () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <MemoryRouter>
                <HomeMusicBlock />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

const notFoundError = () =>
    new AxiosError('not found', 'ERR_BAD_REQUEST', undefined, undefined, {
        status: 404,
        data: { error: 'not found' },
    } as never);

describe('components/home/HomeMusicBlock', () => {
    let apiBaseGet: jest.Mock;

    beforeEach(() => {
        apiBaseGet = jest.requireMock('@/service/index').apiBase.get;
        apiBaseGet.mockReset();
    });

    it('renders the block heading while the backend never answers', () => {
        apiBaseGet.mockImplementation(() => new Promise(() => undefined));
        const { container } = renderBlock();

        expect(screen.getByRole('heading', { name: 'HOME_CONTINUE_LISTENING' })).toBeInTheDocument();
        expect(container.querySelectorAll('.MuiSkeleton-root')).toHaveLength(1);
    });

    it('shows the empty state with an action to open music when no queue was ever saved', async () => {
        apiBaseGet.mockImplementation(async (url: string) => {
            if (url === '/music/library/recent-plays') {
                return { data: { items: [] } };
            }
            throw notFoundError();
        });
        const { container } = renderBlock();

        expect(await screen.findByText('HOME_MUSIC_EMPTY')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'HOME_EMPTY_ACTION_MUSIC' })).toHaveAttribute(
            'href',
            '/music'
        );
        expect(container.querySelector('.MuiSkeleton-root')).not.toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('lists recently played tracks when the saved queue answers 404', async () => {
        apiBaseGet.mockImplementation(async (url: string) => {
            if (url === '/music/library/recent-plays') {
                return { data: { items: [{ track: { id: 5, name: 'plain.mp3' } }] } };
            }
            throw notFoundError();
        });
        renderBlock();

        expect(await screen.findByText('plain.mp3')).toBeInTheDocument();
    });

    it('resumes the saved queue track on success', async () => {
        apiBaseGet.mockImplementation(async (url: string) => {
            if (url === '/music/player-state/queue') {
                return { data: { items: [{ file_id: 4, name: 'bare.mp3' }], current_index: 0 } };
            }
            return { data: {} };
        });
        renderBlock();

        expect(await screen.findByText('bare.mp3')).toBeInTheDocument();
    });

    it('still shows an error for a failure that is not a missing queue', async () => {
        apiBaseGet.mockImplementation(async (url: string) => {
            if (url === '/music/player-state/queue') {
                throw new AxiosError('boom', 'ERR_BAD_RESPONSE', undefined, undefined, {
                    status: 500,
                    data: {},
                } as never);
            }
            return { data: {} };
        });
        renderBlock();

        expect(await screen.findByRole('alert')).toBeInTheDocument();
    });
});
