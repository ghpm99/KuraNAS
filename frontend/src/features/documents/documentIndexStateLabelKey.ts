import type { DocumentIndexStateName } from '@/service/documents';

export const indexStateLabelKeys: Record<DocumentIndexStateName, string> = {
    indexed: 'DOCUMENTS_INDEX_STATE_INDEXED',
    partial: 'DOCUMENTS_INDEX_STATE_PARTIAL',
    name_only: 'DOCUMENTS_INDEX_STATE_NAME_ONLY',
    queued: 'DOCUMENTS_INDEX_STATE_QUEUED',
    failed: 'DOCUMENTS_INDEX_STATE_FAILED',
};

export const findNoticeableIndexStateLabelKey = (indexState: string | undefined) => {
    if (!indexState || indexState === 'indexed') return null;
    return indexStateLabelKeys[indexState as DocumentIndexStateName] ?? null;
};
