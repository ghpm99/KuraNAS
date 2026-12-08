import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import HomeScreen from './HomeScreen';

const mockOpenMediaItem = jest.fn();
const mockNavigate = jest.fn();

jest.mock('@/components/hooks/useMediaOpener/useMediaOpener', () => ({
    __esModule: true,
    default: () => ({ openMediaItem: (...args: unknown[]) => mockOpenMediaItem(...args) }),
}));
jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'),
    useNavigate: () => mockNavigate,
}));

const renderHome = () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <MemoryRouter>
                <HomeScreen />
            </MemoryRouter>
        </QueryClientProvider>
    );
};

describe('components/home/HomeScreen without any service mock', () => {
    it('renders every block with its own error instead of an empty state when the backend is absent', async () => {
        renderHome();

        expect(screen.getByText('HOME_PAGE_TITLE')).toBeInTheDocument();
        expect(screen.getByText('HOME_SHORTCUTS_TITLE')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'HOME_SHORTCUT_UPLOAD' })).toBeInTheDocument();
        await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(9), {
            timeout: 8000,
        });
        expect(screen.queryByText('HOME_RECENT_EMPTY')).not.toBeInTheDocument();
        expect(screen.queryByText('HOME_FAVORITES_EMPTY')).not.toBeInTheDocument();
        expect(screen.queryByText('HOME_VIDEO_EMPTY')).not.toBeInTheDocument();
        expect(screen.queryByText('HOME_MUSIC_EMPTY')).not.toBeInTheDocument();
    }, 15000);
});
