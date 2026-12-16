import { act, renderHook } from '@testing-library/react';
import { createTestFile } from '@/features/files/selection/testFileFactory';
import useFileOperations from './useFileOperations';

const mockEnqueueSnackbar = jest.fn();
const mockTriggerBrowserDownload = jest.fn();
const mockGetSummary = jest.fn();
const mockProbeFileDownload = jest.fn();
const mockConfirmLargeZip = jest.fn();
const mockFileContext = {
    moveFile: jest.fn(),
    copyFile: jest.fn(),
    deleteFile: jest.fn(),
    renameFile: jest.fn(),
    setFilesStarred: jest.fn(),
};

jest.mock('notistack', () => ({
    useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));
jest.mock('@/service/files', () => ({
    ...jest.requireActual('@/service/files'),
    getFilesZipDownloadSummary: (...args: unknown[]) => mockGetSummary(...args),
    probeFileDownload: (...args: unknown[]) => mockProbeFileDownload(...args),
}));
jest.mock('./zipDownloadConfirmation/zipDownloadConfirmationContext', () => ({
    useZipDownloadConfirmation: () => ({
        confirmLargeZip: (...args: unknown[]) => mockConfirmLargeZip(...args),
    }),
}));
jest.mock('@/service/browserDownload', () => ({
    triggerBrowserDownload: (...args: unknown[]) => mockTriggerBrowserDownload(...args),
}));
jest.mock('@/features/files/providers/fileProvider/fileContext', () => ({
    __esModule: true,
    default: () => mockFileContext,
}));
jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, options?: Record<string, string>) =>
            options ? `${key}:${JSON.stringify(options)}` : key,
    }),
}));

const files = [1, 2, 3].map((id) => createTestFile(id));

describe('useFileOperations', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        Object.values(mockFileContext).forEach((operation) =>
            operation.mockResolvedValue(undefined)
        );
    });

    it('reports one success summary with the count when every delete works', async () => {
        const { result } = renderHook(() => useFileOperations());

        await act(async () => {
            await result.current.deleteFiles(files);
        });

        expect(mockFileContext.deleteFile).toHaveBeenCalledTimes(3);
        expect(mockEnqueueSnackbar).toHaveBeenCalledTimes(1);
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith(
            'FILES_BULK_DELETE_SUCCESS:{"count":"3"}',
            { variant: 'success' }
        );
    });

    it('passes the permanent flag to every delete', async () => {
        const { result } = renderHook(() => useFileOperations());

        await act(async () => {
            await result.current.deleteFiles(files, true);
        });

        expect(mockFileContext.deleteFile).toHaveBeenCalledWith(files[0]!.id, true);
        expect(mockFileContext.deleteFile).toHaveBeenCalledTimes(3);
    });

    it('uses the single-item message for one file', async () => {
        const { result } = renderHook(() => useFileOperations());

        await act(async () => {
            await result.current.deleteFiles([files[0]!]);
        });

        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ACTION_DELETE_SUCCESS', {
            variant: 'success',
        });
    });

    it('summarizes a bulk delete with one failure using the backend message verbatim', async () => {
        mockFileContext.deleteFile.mockImplementation(async (fileId: number) => {
            if (fileId === 2) throw { response: { data: { error: 'Pasta protegida' } } };
        });
        const { result } = renderHook(() => useFileOperations());

        let outcome: Awaited<ReturnType<typeof result.current.deleteFiles>> | undefined;
        await act(async () => {
            outcome = await result.current.deleteFiles(files);
        });

        expect(outcome?.failedFiles.map((file) => file.id)).toEqual([2]);
        expect(mockEnqueueSnackbar).toHaveBeenCalledTimes(1);
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith(
            'FILES_BULK_PARTIAL_SUMMARY:{"succeeded":"2","failed":"1","message":"Pasta protegida"}',
            { variant: 'warning' }
        );
    });

    it('reports a single failure with the backend message or the fallback key', async () => {
        const { result } = renderHook(() => useFileOperations());

        mockFileContext.moveFile.mockRejectedValueOnce({
            response: { data: { error: 'Destino inválido' } },
        });
        await act(async () => {
            await result.current.moveFiles([files[0]!], { folderId: 9 });
        });
        expect(mockEnqueueSnackbar).toHaveBeenLastCalledWith('Destino inválido', {
            variant: 'error',
        });
        expect(mockFileContext.moveFile).toHaveBeenCalledWith(1, 9, undefined);

        mockFileContext.copyFile.mockRejectedValueOnce(new Error('network'));
        await act(async () => {
            await result.current.copyFiles([files[0]!], { path: '/dest' });
        });
        expect(mockEnqueueSnackbar).toHaveBeenLastCalledWith('ERROR_COPY_FAILED', {
            variant: 'error',
        });
        expect(mockFileContext.copyFile).toHaveBeenCalledWith(1, undefined, '/dest');
    });

    it('reports an all-failed summary with the failure count', async () => {
        mockFileContext.moveFile.mockRejectedValue({
            response: { data: { error: 'Sem permissão' } },
        });
        const { result } = renderHook(() => useFileOperations());

        await act(async () => {
            await result.current.moveFiles(files, { folderId: 9 });
        });

        expect(mockEnqueueSnackbar).toHaveBeenCalledWith(
            'FILES_BULK_FAILED_SUMMARY:{"failed":"3","message":"Sem permissão"}',
            { variant: 'error' }
        );
    });

    it('renames one file', async () => {
        const { result } = renderHook(() => useFileOperations());

        await act(async () => {
            await result.current.renameSingleFile(files[0]!, 'novo.txt');
        });

        expect(mockFileContext.renameFile).toHaveBeenCalledWith(1, 'novo.txt');
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ACTION_RENAME_SUCCESS', {
            variant: 'success',
        });
    });

    it('favorites every selected file with one call when the selection is mixed', async () => {
        mockFileContext.setFilesStarred.mockResolvedValue([1, 2, 3]);
        const { result } = renderHook(() => useFileOperations());
        const mixedFiles = [
            createTestFile(1, { starred: true }),
            createTestFile(2),
            createTestFile(3),
        ];

        let outcome: Awaited<ReturnType<typeof result.current.toggleFavorites>> | undefined;
        await act(async () => {
            outcome = await result.current.toggleFavorites(mixedFiles);
        });

        expect(mockFileContext.setFilesStarred).toHaveBeenCalledTimes(1);
        expect(mockFileContext.setFilesStarred).toHaveBeenCalledWith([1, 2, 3], true);
        expect(outcome?.succeededFiles).toHaveLength(3);
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith(
            'FILES_BULK_FAVORITE_SUCCESS:{"count":"3"}',
            { variant: 'success' }
        );
    });

    it('unfavorites every selected file when all are already starred', async () => {
        mockFileContext.setFilesStarred.mockResolvedValue([1, 2]);
        const { result } = renderHook(() => useFileOperations());
        const starredFiles = [
            createTestFile(1, { starred: true }),
            createTestFile(2, { starred: true }),
        ];

        await act(async () => {
            await result.current.toggleFavorites(starredFiles);
        });

        expect(mockFileContext.setFilesStarred).toHaveBeenCalledWith([1, 2], false);
    });

    it('keeps files the server did not find out of the succeeded list without a failure message', async () => {
        mockFileContext.setFilesStarred.mockResolvedValue([1]);
        const { result } = renderHook(() => useFileOperations());

        let outcome: Awaited<ReturnType<typeof result.current.toggleFavorites>> | undefined;
        await act(async () => {
            outcome = await result.current.toggleFavorites([createTestFile(1), createTestFile(2)]);
        });

        expect(outcome?.succeededFiles.map((file) => file.id)).toEqual([1]);
        expect(outcome?.failedFiles).toEqual([]);
    });

    it('reports the server error message and fails every file when the batch call rejects', async () => {
        mockFileContext.setFilesStarred.mockRejectedValue({
            response: { data: { error: 'Limite excedido' } },
        });
        const { result } = renderHook(() => useFileOperations());

        let outcome: Awaited<ReturnType<typeof result.current.toggleFavorites>> | undefined;
        await act(async () => {
            outcome = await result.current.toggleFavorites([createTestFile(1), createTestFile(2)]);
        });

        expect(outcome?.succeededFiles).toEqual([]);
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith(
            'FILES_BULK_FAILED_SUMMARY:{"failed":"2","message":"Limite excedido"}',
            { variant: 'error' }
        );
    });

    it('does nothing when there are no files to favorite', async () => {
        const { result } = renderHook(() => useFileOperations());

        await act(async () => {
            await result.current.toggleFavorites([]);
        });

        expect(mockFileContext.setFilesStarred).not.toHaveBeenCalled();
        expect(mockEnqueueSnackbar).not.toHaveBeenCalled();
    });

    describe('downloadFiles', () => {
        const folder = createTestFile(9, { type: 1, name: 'photos' });
        const smallSummary = { fileCount: 3, totalSizeBytes: 100 };
        const largeSummary = { fileCount: 3, totalSizeBytes: 2 * 1024 ** 3 };

        it('does nothing for an empty list', async () => {
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles([]));

            expect(mockTriggerBrowserDownload).not.toHaveBeenCalled();
            expect(mockGetSummary).not.toHaveBeenCalled();
        });

        it('downloads a single regular file after the probe succeeds, without a summary', async () => {
            mockProbeFileDownload.mockResolvedValue(undefined);
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles([files[0]!]));

            expect(mockProbeFileDownload).toHaveBeenCalledWith(1);
            expect(mockGetSummary).not.toHaveBeenCalled();
            expect(mockTriggerBrowserDownload).toHaveBeenCalledWith(
                expect.stringContaining('/files/download/1'),
                'file-1.txt'
            );
        });

        it('shows the server message and does not download when the probe answers 404', async () => {
            mockProbeFileDownload.mockRejectedValue({
                response: { data: { error: 'Arquivo não encontrado' } },
            });
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles([files[0]!]));

            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('Arquivo não encontrado', {
                variant: 'error',
            });
            expect(mockTriggerBrowserDownload).not.toHaveBeenCalled();
        });

        it('shows the generic message when the probe fails without a body', async () => {
            mockProbeFileDownload.mockRejectedValue(new Error('Network Error'));
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles([files[0]!]));

            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_DOWNLOAD_FAILED', {
                variant: 'error',
            });
            expect(mockTriggerBrowserDownload).not.toHaveBeenCalled();
        });

        it('ignores a second click while the probe is pending', async () => {
            let resolveProbe!: () => void;
            mockProbeFileDownload.mockReturnValue(
                new Promise<void>((resolve) => {
                    resolveProbe = resolve;
                })
            );
            const { result } = renderHook(() => useFileOperations());

            let firstCall!: Promise<void>;
            await act(async () => {
                firstCall = result.current.downloadFiles([files[0]!]);
                await result.current.downloadFiles([files[0]!]);
            });
            await act(async () => {
                resolveProbe();
                await firstCall;
            });

            expect(mockProbeFileDownload).toHaveBeenCalledTimes(1);
            expect(mockTriggerBrowserDownload).toHaveBeenCalledTimes(1);
        });

        it('does not probe folders or several files', async () => {
            mockGetSummary.mockResolvedValue(smallSummary);
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles([folder]));
            await act(async () => result.current.downloadFiles(files));

            expect(mockProbeFileDownload).not.toHaveBeenCalled();
        });

        it('downloads a small single folder through its url after the summary', async () => {
            mockGetSummary.mockResolvedValue(smallSummary);
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles([folder]));

            expect(mockGetSummary).toHaveBeenCalledWith([9]);
            expect(mockTriggerBrowserDownload).toHaveBeenCalledWith(
                expect.stringContaining('/files/download/9'),
                'photos'
            );
        });

        it('downloads several small files as a zip', async () => {
            mockGetSummary.mockResolvedValue(smallSummary);
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles(files));

            expect(mockConfirmLargeZip).not.toHaveBeenCalled();
            expect(mockTriggerBrowserDownload).toHaveBeenCalledWith(
                expect.stringContaining('1,2,3')
            );
        });

        it('downloads a large zip only after the user confirms', async () => {
            mockGetSummary.mockResolvedValue(largeSummary);
            mockConfirmLargeZip.mockResolvedValue(true);
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles(files));

            expect(mockConfirmLargeZip).toHaveBeenCalledWith(largeSummary);
            expect(mockTriggerBrowserDownload).toHaveBeenCalledTimes(1);
        });

        it('does not download a large zip when the user cancels', async () => {
            mockGetSummary.mockResolvedValue(largeSummary);
            mockConfirmLargeZip.mockResolvedValue(false);
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles(files));

            expect(mockTriggerBrowserDownload).not.toHaveBeenCalled();
        });

        it('shows the server message and does not download when the summary fails', async () => {
            mockGetSummary.mockRejectedValue({ response: { data: { error: 'not found' } } });
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles(files));

            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('not found', { variant: 'error' });
            expect(mockTriggerBrowserDownload).not.toHaveBeenCalled();
        });

        it('falls back to the generic message when the failure has no server message', async () => {
            mockGetSummary.mockRejectedValue(new Error('network'));
            const { result } = renderHook(() => useFileOperations());

            await act(async () => result.current.downloadFiles(files));

            expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ERROR_DOWNLOAD_FAILED', {
                variant: 'error',
            });
        });

        it('ignores a second call while the summary is pending', async () => {
            let resolveSummary!: (summary: typeof smallSummary) => void;
            mockGetSummary.mockReturnValue(
                new Promise((resolve) => {
                    resolveSummary = resolve;
                })
            );
            const { result } = renderHook(() => useFileOperations());

            let firstCall!: Promise<void>;
            await act(async () => {
                firstCall = result.current.downloadFiles(files);
                await result.current.downloadFiles(files);
            });
            await act(async () => {
                resolveSummary(smallSummary);
                await firstCall;
            });

            expect(mockGetSummary).toHaveBeenCalledTimes(1);
            expect(mockTriggerBrowserDownload).toHaveBeenCalledTimes(1);
        });
    });

    it('copies paths when the clipboard is available and reports when it is not', async () => {
        const { result } = renderHook(() => useFileOperations());

        Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true });
        await act(async () => {
            await result.current.copyPaths(files);
        });
        expect(mockEnqueueSnackbar).toHaveBeenLastCalledWith('ERROR_COPY_PATH_FAILED', {
            variant: 'error',
        });

        const writeText = jest.fn().mockResolvedValue(undefined);
        Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
        await act(async () => {
            await result.current.copyPaths(files);
        });
        expect(writeText).toHaveBeenCalledWith(
            '/library/file-1.txt\n/library/file-2.txt\n/library/file-3.txt'
        );
        expect(mockEnqueueSnackbar).toHaveBeenLastCalledWith('FILES_COPY_PATH_SUCCESS', {
            variant: 'success',
        });

        writeText.mockRejectedValueOnce(new Error('denied'));
        await act(async () => {
            await result.current.copyPaths(files);
        });
        expect(mockEnqueueSnackbar).toHaveBeenLastCalledWith('ERROR_COPY_PATH_FAILED', {
            variant: 'error',
        });
    });
});
