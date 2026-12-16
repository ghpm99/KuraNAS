import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import useLibraryRootFolder from './useLibraryRootFolder';

const mockGet = jest.fn();

jest.mock('@/service', () => ({
    apiBase: { get: (...args: unknown[]) => mockGet(...args) },
}));

const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
);

const routeLibraries = (libraries: unknown) => {
    mockGet.mockImplementation((url: string, config?: { params?: { path: string } }) => {
        if (url === '/libraries') return Promise.resolve({ data: libraries });
        if (url === '/files/by-disk-path') {
            return Promise.resolve({ data: { id: config?.params?.path === '/data/music' ? 7 : 99 } });
        }
        return Promise.reject(new Error('no backend'));
    });
};

describe('useLibraryRootFolder', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('does not break without a backend', async () => {
        mockGet.mockRejectedValue(new Error('no backend'));

        const { result } = renderHook(() => useLibraryRootFolder('music'), { wrapper });

        expect(result.current.status).toBe('loading');
        await waitFor(() => expect(result.current.status).toBe('error'));
        expect(result.current.root).toBeUndefined();
    });

    it('is ready with the folder id of the requested category only', async () => {
        routeLibraries([
            { category: 'videos', path: '/data/videos' },
            { category: 'music', path: '/data/music' },
        ]);

        const { result } = renderHook(() => useLibraryRootFolder('music'), { wrapper });

        await waitFor(() => expect(result.current.status).toBe('ready'));
        expect(result.current.root?.id).toBe(7);
        expect(mockGet).toHaveBeenCalledWith('/files/by-disk-path', {
            params: { path: '/data/music' },
        });
        expect(mockGet).not.toHaveBeenCalledWith('/files/by-disk-path', {
            params: { path: '/data/videos' },
        });
    });

    it('is not configured when the category has no library', async () => {
        routeLibraries([{ category: 'videos', path: '/data/videos' }]);

        const { result } = renderHook(() => useLibraryRootFolder('images'), { wrapper });

        await waitFor(() => expect(result.current.status).toBe('not-configured'));
        expect(result.current.root).toBeUndefined();
    });
});
