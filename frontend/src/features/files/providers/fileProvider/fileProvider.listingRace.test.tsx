import { act, renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import FileProvider from './index';
import { useFile } from './fileContext';
import { apiBase } from '@/service';
import { buildServerPage } from '@/shared/test/buildServerPage';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));

let mockPathname = '/files/animes/frieren';

jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'),
    useLocation: () => ({
        pathname: mockPathname,
        search: '',
        hash: '',
        state: null,
        key: 'default',
    }),
    useNavigate: () => jest.fn(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock };

const entry = (id: number, name: string, path: string, parentPath: string, type: number) => ({
    id,
    name,
    path,
    parent_path: parentPath,
    type,
    directory_content_count: 1,
});

const animesFolder = entry(2, 'animes', '/animes', '/', 1);
const frierenFolder = entry(3, 'frieren', '/animes/frieren', '/animes', 1);
const episodes = [
    entry(10, 'ep01.mkv', '/animes/frieren/ep01.mkv', '/animes/frieren', 2),
    entry(11, 'ep02.mkv', '/animes/frieren/ep02.mkv', '/animes/frieren', 2),
];

const page = (items: unknown[]) => buildServerPage(items, { page: 1, pageSize: 60, hasNext: false });

const resolveLater = <T,>(value: T, delayMs: number) =>
    new Promise<T>((resolve) => setTimeout(() => resolve(value), delayMs));

const wrapper = ({ children }: { children: ReactNode }) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return (
        <QueryClientProvider client={client}>
            <FileProvider>{children}</FileProvider>
        </QueryClientProvider>
    );
};

const mockBackendWithSlowAncestorLevel = () => {
    mockedApi.get.mockImplementation((url: string, config?: { params?: { file_parent?: number } }) => {
        if (url === '/files/path') return Promise.resolve({ data: page([frierenFolder]) });
        if (url === '/files/ancestors/3') {
            return Promise.resolve({
                data: [
                    { id: 1, name: 'main', path: '/', type: 1 },
                    { id: 2, name: 'animes', path: '/animes', type: 1 },
                ],
            });
        }
        if (url === '/files/tree') {
            const parentId = config?.params?.file_parent;
            if (parentId === 3) return Promise.resolve({ data: page(episodes) });
            if (parentId === 2) return resolveLater({ data: page([frierenFolder]) }, 50);
            return Promise.resolve({ data: page([animesFolder]) });
        }
        return Promise.resolve({ data: [] });
    });
};

describe('FileProvider opened folder listing vs tree expansion race', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockPathname = '/files/animes/frieren';
    });

    it('keeps the opened folder children when the ancestor level arrives after its listing', async () => {
        mockBackendWithSlowAncestorLevel();

        const { result } = renderHook(() => useFile(), { wrapper });

        await waitFor(() => {
            expect(result.current.files[0]?.file_children?.[0]?.id).toBe(3);
        });

        expect(result.current.selectedItem?.id).toBe(3);
        expect(result.current.selectedItem?.file_children?.map((child) => child.id)).toEqual([10, 11]);
        expect(result.current.files[0]?.file_children?.[0]?.file_children?.map((child) => child.id)).toEqual([
            10, 11,
        ]);
    });

    it('keeps the current folder open while the next folder path is still resolving', async () => {
        mockPathname = '/files/animes';
        let releaseFrierenPath: () => void = () => {};
        mockedApi.get.mockImplementation(
            (url: string, config?: { params?: { file_parent?: number; path?: string } }) => {
                if (url === '/files/path' && config?.params?.path === '/animes/frieren') {
                    return new Promise((resolve) => {
                        releaseFrierenPath = () => resolve({ data: page([frierenFolder]) });
                    });
                }
                if (url === '/files/path') return Promise.resolve({ data: page([animesFolder]) });
                if (url.startsWith('/files/ancestors/')) {
                    return Promise.resolve({ data: [{ id: 1, name: 'main', path: '/', type: 1 }] });
                }
                if (url === '/files/tree') {
                    const parentId = config?.params?.file_parent;
                    if (parentId === 3) return Promise.resolve({ data: page(episodes) });
                    if (parentId === 2) return Promise.resolve({ data: page([frierenFolder]) });
                    return Promise.resolve({ data: page([animesFolder]) });
                }
                return Promise.resolve({ data: [] });
            }
        );

        const { result, rerender } = renderHook(() => useFile(), { wrapper });
        await waitFor(() => {
            expect(result.current.selectedItem?.file_children?.map((child) => child.id)).toEqual([3]);
        });

        mockPathname = '/files/animes/frieren';
        rerender();

        expect(result.current.selectedItem?.id).toBe(2);
        await act(async () => {
            releaseFrierenPath();
        });
        await waitFor(() => {
            expect(result.current.selectedItem?.file_children?.map((child) => child.id)).toEqual([10, 11]);
        });
        expect(result.current.selectedItem?.id).toBe(3);
    });
});
