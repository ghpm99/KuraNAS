import { getPendingStages, getScanStatus, requestReindex } from './indexing';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

describe('service/indexing', () => {
    beforeEach(() => jest.clearAllMocks());

    it('returns the job id of an accepted folder reindex', async () => {
        mockedApi.post.mockResolvedValue({ data: { job_id: 7 } });

        const result = await requestReindex({ scope: 'folder', folderId: 12 });

        expect(mockedApi.post).toHaveBeenCalledWith('/indexing/reindex', {
            scope: 'folder',
            folder_id: 12,
        });
        expect(result).toEqual({ jobId: 7, isAlreadyRunning: false });
    });

    it('sends root and all scopes with their own payload', async () => {
        mockedApi.post.mockResolvedValue({ data: { job_id: 1 } });

        await requestReindex({ scope: 'root', rootId: 3 });
        await requestReindex({ scope: 'all' });

        expect(mockedApi.post).toHaveBeenNthCalledWith(1, '/indexing/reindex', {
            scope: 'root',
            root_id: 3,
        });
        expect(mockedApi.post).toHaveBeenNthCalledWith(2, '/indexing/reindex', { scope: 'all' });
    });

    it('treats 409 with job_id as an already running job', async () => {
        mockedApi.post.mockRejectedValue({
            response: { status: 409, data: { error: 'em andamento', job_id: 9 } },
        });

        const result = await requestReindex({ scope: 'all' });

        expect(result).toEqual({ jobId: 9, isAlreadyRunning: true });
    });

    it('rethrows other failures', async () => {
        const failure = { response: { status: 404, data: { error: 'não existe' } } };
        mockedApi.post.mockRejectedValue(failure);

        await expect(requestReindex({ scope: 'folder', folderId: 1 })).rejects.toBe(failure);
    });

    it('rethrows 409 without job_id', async () => {
        const failure = { response: { status: 409, data: { error: 'conflito' } } };
        mockedApi.post.mockRejectedValue(failure);

        await expect(requestReindex({ scope: 'all' })).rejects.toBe(failure);
    });

    it('normalizes a complete scan status payload', async () => {
        mockedApi.get.mockResolvedValue({
            data: {
                state: 'indexing',
                active_job_id: 42,
                last_full_scan_at: '2026-12-01T10:00:00Z',
                last_full_scan_status: 'partial_fail',
                next_scan_at: '2026-12-02T10:00:00Z',
                scan_interval_hours: 24,
            },
        });

        const scanStatus = await getScanStatus();

        expect(mockedApi.get).toHaveBeenCalledWith('/indexing/scan-status');
        expect(scanStatus).toEqual({
            state: 'indexing',
            activeJobId: 42,
            lastFullScanAt: '2026-12-01T10:00:00Z',
            lastFullScanStatus: 'partial_fail',
            nextScanAt: '2026-12-02T10:00:00Z',
            scanIntervalHours: 24,
        });
    });

    it('tolerates a partial scan status payload with an unknown state', async () => {
        mockedApi.get.mockResolvedValue({
            data: { state: 'weird', last_full_scan_status: 'nope', next_scan_at: '' },
        });

        expect(await getScanStatus()).toEqual({
            state: 'unknown',
            activeJobId: null,
            lastFullScanAt: null,
            lastFullScanStatus: null,
            nextScanAt: null,
            scanIntervalHours: 0,
        });
    });

    it('tolerates a scan status response that is not an object', async () => {
        mockedApi.get.mockResolvedValue({ data: null });

        expect((await getScanStatus()).state).toBe('unknown');
    });

    it('normalizes the pending stages counts', async () => {
        mockedApi.get.mockResolvedValue({
            data: { checksum: 3, metadata: 2, thumbnail: 1, document_text: 5 },
        });

        const pendingStages = await getPendingStages();

        expect(mockedApi.get).toHaveBeenCalledWith('/indexing/pending-stages');
        expect(pendingStages).toEqual({ checksum: 3, metadata: 2, thumbnail: 1, documentText: 5 });
    });

    it('defaults missing or invalid pending stage counts to zero', async () => {
        mockedApi.get.mockResolvedValue({ data: { checksum: 'x', thumbnail: 4 } });

        expect(await getPendingStages()).toEqual({
            checksum: 0,
            metadata: 0,
            thumbnail: 4,
            documentText: 0,
        });
    });

    it('propagates scan status failures to the caller', async () => {
        const failure = { response: { status: 500, data: { error: 'falhou' } } };
        mockedApi.get.mockRejectedValue(failure);

        await expect(getScanStatus()).rejects.toBe(failure);
        await expect(getPendingStages()).rejects.toBe(failure);
    });
});
