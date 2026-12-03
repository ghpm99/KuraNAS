import { act, renderHook, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import useTakeoutUploadQueue from './useTakeoutUploadQueue';

jest.mock('@/service', () => ({
    apiBase: { post: jest.fn(), get: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { post: jest.Mock };

const initCallCount = (): number =>
    mockedApi.post.mock.calls.filter(([url]) => url === '/takeout/upload/init').length;

const respondToUpload = (url: string) => {
    if (url === '/takeout/upload/init') {
        return Promise.resolve({
            data: { upload_id: 'u1', chunk_size: 100, received_size: 0, resumed: false },
        });
    }
    if (url === '/takeout/upload/chunk') return Promise.resolve({ data: { received: true } });
    return Promise.resolve({ data: { job_id: 1, import_id: 7, message: 'ok' } });
};

describe('components/takeout/useTakeoutUploadQueue retry', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('re-runs the upload from scratch after an upload error and reaches done', async () => {
        mockedApi.post.mockRejectedValueOnce({
            response: { data: { error: 'disco cheio' } },
        });
        const { result } = renderHook(() => useTakeoutUploadQueue());
        act(() => result.current.addFile(new File(['0123456789'], 'a.zip')));
        await act(async () => {
            await result.current.startQueue();
        });
        expect(result.current.entries[0]!.state).toBe('error');
        expect(result.current.entries[0]!.errorMessage).toBe('disco cheio');

        mockedApi.post.mockImplementation(respondToUpload);
        act(() => result.current.retryEntry(result.current.entries[0]!.id));

        await waitFor(() => expect(result.current.entries[0]!.state).toBe('done'));
        expect(initCallCount()).toBe(2);
        expect(result.current.entries[0]!.importId).toBe(7);
        expect(result.current.entries[0]!.errorMessage).toBe('');
    });

    it('does nothing when retrying a rejected entry', () => {
        const { result } = renderHook(() => useTakeoutUploadQueue());
        act(() => result.current.addFile(new File(['x'], 'photo.png')));

        act(() => result.current.retryEntry(result.current.entries[0]!.id));

        expect(result.current.entries[0]!.state).toBe('rejected');
        expect(mockedApi.post).not.toHaveBeenCalled();
    });
});
