import { apiBase } from '@/service';

export type ReindexScope =
    { scope: 'all' } | { scope: 'root'; rootId: number } | { scope: 'folder'; folderId: number };

export type ReindexRequestResult = {
    jobId: number;
    isAlreadyRunning: boolean;
};

type ReindexJobResponse = { job_id: number };

const HTTP_STATUS_CONFLICT = 409;

const buildReindexPayload = (reindexScope: ReindexScope) => {
    switch (reindexScope.scope) {
        case 'root':
            return { scope: 'root', root_id: reindexScope.rootId };
        case 'folder':
            return { scope: 'folder', folder_id: reindexScope.folderId };
        default:
            return { scope: 'all' };
    }
};

const extractRunningJobId = (error: unknown): number | undefined => {
    const response = (
        error as { response?: { status?: number; data?: Partial<ReindexJobResponse> } } | null
    )?.response;
    if (response?.status !== HTTP_STATUS_CONFLICT) return undefined;
    return typeof response.data?.job_id === 'number' ? response.data.job_id : undefined;
};

export const requestReindex = async (reindexScope: ReindexScope): Promise<ReindexRequestResult> => {
    try {
        const response = await apiBase.post<ReindexJobResponse>(
            '/indexing/reindex',
            buildReindexPayload(reindexScope)
        );
        return { jobId: response.data.job_id, isAlreadyRunning: false };
    } catch (error) {
        const runningJobId = extractRunningJobId(error);
        if (runningJobId === undefined) throw error;
        return { jobId: runningJobId, isAlreadyRunning: true };
    }
};

export type ScanState = 'up_to_date' | 'indexing' | 'error' | 'unknown';

export type LastScanStatus = 'completed' | 'partial_fail' | 'failed';

export type ScanStatus = {
    state: ScanState;
    activeJobId: number | null;
    lastFullScanAt: string | null;
    lastFullScanStatus: LastScanStatus | null;
    nextScanAt: string | null;
    scanIntervalHours: number;
};

export type PendingStages = {
    checksum: number;
    metadata: number;
    thumbnail: number;
    documentText: number;
};

const knownScanStates: readonly ScanState[] = ['up_to_date', 'indexing', 'error'];
const knownLastScanStatuses: readonly LastScanStatus[] = ['completed', 'partial_fail', 'failed'];

const asRecord = (payload: unknown): Record<string, unknown> =>
    typeof payload === 'object' && payload !== null ? (payload as Record<string, unknown>) : {};

const asCount = (candidate: unknown): number =>
    typeof candidate === 'number' && Number.isFinite(candidate) ? candidate : 0;

const asNullableNumber = (candidate: unknown): number | null =>
    typeof candidate === 'number' && Number.isFinite(candidate) ? candidate : null;

const asNullableText = (candidate: unknown): string | null =>
    typeof candidate === 'string' && candidate !== '' ? candidate : null;

const asScanState = (candidate: unknown): ScanState =>
    knownScanStates.find((scanState) => scanState === candidate) ?? 'unknown';

const asLastScanStatus = (candidate: unknown): LastScanStatus | null =>
    knownLastScanStatuses.find((lastScanStatus) => lastScanStatus === candidate) ?? null;

export const getScanStatus = async (): Promise<ScanStatus> => {
    const response = await apiBase.get<unknown>('/indexing/scan-status');
    const payload = asRecord(response.data);
    return {
        state: asScanState(payload.state),
        activeJobId: asNullableNumber(payload.active_job_id),
        lastFullScanAt: asNullableText(payload.last_full_scan_at),
        lastFullScanStatus: asLastScanStatus(payload.last_full_scan_status),
        nextScanAt: asNullableText(payload.next_scan_at),
        scanIntervalHours: asCount(payload.scan_interval_hours),
    };
};

export const getPendingStages = async (): Promise<PendingStages> => {
    const response = await apiBase.get<unknown>('/indexing/pending-stages');
    const payload = asRecord(response.data);
    return {
        checksum: asCount(payload.checksum),
        metadata: asCount(payload.metadata),
        thumbnail: asCount(payload.thumbnail),
        documentText: asCount(payload.document_text),
    };
};
