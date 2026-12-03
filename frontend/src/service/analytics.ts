import type { Pagination } from '@/types/pagination';
import { apiBase } from './index';
import {
    AIUsage,
    AnalyticsPeriod,
    DuplicateCategory,
    DuplicateGroup,
    DuplicateGroupDetail,
    DuplicatesSummary,
    DuplicatesType,
    ExtensionStat,
    FolderUsage,
    HealthStatus,
    HotFolder,
    LibraryStats,
    ProcessingFailure,
    ProcessingRetryResult,
    ProcessingStage,
    ProcessingStats,
    RecentFile,
    StorageStatsResponse,
    TimeSeriesPoint,
    TrashStats,
    TypeBreakdown,
} from '@/types/analytics';

export const fetchAnalyticsStorage = async (
    period: AnalyticsPeriod
): Promise<StorageStatsResponse> => {
    const response = await apiBase.get<StorageStatsResponse>('/analytics/storage', {
        params: { period },
    });
    return response.data;
};

export const fetchAnalyticsTimeSeries = async (
    period: AnalyticsPeriod
): Promise<TimeSeriesPoint[]> => {
    const response = await apiBase.get<TimeSeriesPoint[]>('/analytics/timeseries', {
        params: { period },
    });
    return response.data;
};

export const fetchAnalyticsTypes = async (): Promise<TypeBreakdown[]> => {
    const response = await apiBase.get<TypeBreakdown[]>('/analytics/types');
    return response.data;
};

export const fetchAnalyticsExtensions = async (limit?: number): Promise<ExtensionStat[]> => {
    const response = await apiBase.get<ExtensionStat[]>('/analytics/extensions', {
        params: limit ? { limit } : undefined,
    });
    return response.data;
};

export const fetchAnalyticsRecentFiles = async (limit?: number): Promise<RecentFile[]> => {
    const response = await apiBase.get<RecentFile[]>('/analytics/recent-files', {
        params: limit ? { limit } : undefined,
    });
    return response.data;
};

export const fetchAnalyticsTopFolders = async (limit?: number): Promise<FolderUsage[]> => {
    const response = await apiBase.get<FolderUsage[]>('/analytics/top-folders', {
        params: limit ? { limit } : undefined,
    });
    return response.data;
};

export const fetchAnalyticsHotFolders = async (
    period: AnalyticsPeriod,
    limit?: number
): Promise<HotFolder[]> => {
    const response = await apiBase.get<HotFolder[]>('/analytics/hot-folders', {
        params: { period, ...(limit ? { limit } : {}) },
    });
    return response.data;
};

export const fetchAnalyticsDuplicates = async (
    type?: DuplicatesType
): Promise<DuplicatesSummary> => {
    const response = await apiBase.get<DuplicatesSummary>('/analytics/duplicates', {
        params: type ? { type } : undefined,
    });
    return response.data;
};

export const fetchAnalyticsDuplicateGroups = async (
    limit?: number,
    type?: DuplicatesType
): Promise<DuplicateGroup[]> => {
    const response = await apiBase.get<DuplicateGroup[]>('/analytics/duplicates/groups', {
        params:
            limit || type ? { ...(limit ? { limit } : {}), ...(type ? { type } : {}) } : undefined,
    });
    return response.data;
};

type DuplicateGroupsPageParams = {
    page: number;
    pageSize: number;
    type?: DuplicateCategory;
};

export const getDuplicateGroupsPage = async ({
    page,
    pageSize,
    type,
}: DuplicateGroupsPageParams): Promise<Pagination<DuplicateGroupDetail>> => {
    const response = await apiBase.get<Pagination<DuplicateGroupDetail>>(
        '/analytics/duplicates/groups',
        { params: { page, page_size: pageSize, ...(type ? { type } : {}) } }
    );
    return response.data;
};

export const fetchAnalyticsLibrary = async (): Promise<LibraryStats> => {
    const response = await apiBase.get<LibraryStats>('/analytics/library');
    return response.data;
};

const processingStatsCountFields: ReadonlyArray<keyof ProcessingStats> = [
    'metadata_pending',
    'metadata_failed',
    'thumbnail_pending',
    'thumbnail_failed',
    'recurring_timeouts',
];

const isProcessingStats = (payload: unknown): payload is ProcessingStats =>
    typeof payload === 'object' &&
    payload !== null &&
    processingStatsCountFields.every(
        (countField) => typeof (payload as Record<string, unknown>)[countField] === 'number'
    );

export const fetchAnalyticsProcessing = async (): Promise<ProcessingStats> => {
    const response = await apiBase.get<ProcessingStats>('/analytics/processing');
    if (!isProcessingStats(response.data)) {
        throw new Error('invalid analytics processing response');
    }
    return response.data;
};

export const fetchAnalyticsHealth = async (): Promise<HealthStatus> => {
    const response = await apiBase.get<HealthStatus>('/analytics/health');
    return response.data;
};

export const fetchAnalyticsAIUsage = async (period?: AnalyticsPeriod): Promise<AIUsage> => {
    const response = await apiBase.get<AIUsage>('/analytics/ai-usage', {
        params: period ? { period } : undefined,
    });
    return response.data;
};

export const getAnalyticsTrash = async (): Promise<TrashStats> => {
    const response = await apiBase.get<TrashStats>('/analytics/trash');
    const trash = response.data;
    if (typeof trash?.item_count !== 'number' || typeof trash?.size_bytes !== 'number') {
        throw new Error('invalid analytics trash response');
    }
    return trash;
};

type ProcessingFailuresParams = {
    page: number;
    pageSize: number;
    stage?: ProcessingStage;
};

export const listProcessingFailures = async ({
    page,
    pageSize,
    stage,
}: ProcessingFailuresParams): Promise<Pagination<ProcessingFailure>> => {
    const response = await apiBase.get<Pagination<ProcessingFailure>>(
        '/analytics/processing/failures',
        { params: { page, page_size: pageSize, ...(stage ? { stage } : {}) } }
    );
    if (!Array.isArray(response.data?.items)) {
        throw new Error('invalid processing failures response');
    }
    return response.data;
};

export const retryFailedProcessing = async (
    stage?: ProcessingStage
): Promise<ProcessingRetryResult> => {
    const response = await apiBase.post<ProcessingRetryResult>(
        '/analytics/processing/retry-failed',
        stage ? { stage } : {}
    );
    const jobId = response.data?.job_id;
    if (jobId !== null && typeof jobId !== 'number') {
        throw new Error('invalid processing retry response');
    }
    return response.data;
};
