import { getAnalyticsRoute } from '@/app/routes';
import { processingStageQueryParam } from '@/components/analytics/processingStageFilter';
import { processingFailuresSectionId } from '@/components/analytics/processingFailuresSectionId';
import { type ProcessingStage } from '@/types/analytics';

export const buildProcessingFailuresHref = (stage?: ProcessingStage) => {
    const stageQuery = stage ? `?${processingStageQueryParam}=${stage}` : '';
    return `${getAnalyticsRoute('library')}${stageQuery}#${processingFailuresSectionId}`;
};
