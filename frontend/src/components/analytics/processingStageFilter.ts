import { processingStages, type ProcessingStage } from '@/types/analytics';

export const processingStageQueryParam = 'stage';

export const parseProcessingStage = (search: string): ProcessingStage | undefined => {
    const rawStage = new URLSearchParams(search).get(processingStageQueryParam);
    return processingStages.find((stage) => stage === rawStage);
};

export const processingStageLabelKeys: Record<ProcessingStage, string> = {
    checksum: 'ANALYTICS_STAGE_CHECKSUM',
    metadata: 'ANALYTICS_STAGE_METADATA',
    thumbnail: 'ANALYTICS_STAGE_THUMBNAIL',
    document_text: 'ANALYTICS_STAGE_DOCUMENT_TEXT',
    ai: 'ANALYTICS_STAGE_AI',
};
