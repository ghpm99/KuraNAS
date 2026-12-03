const aiFunctionLabelKeys: ReadonlyMap<string, string> = new Map(
    Object.entries({
        image_classification: 'ANALYTICS_AI_FUNCTION_IMAGE_CLASSIFICATION',
        music_artist_clusters: 'ANALYTICS_AI_FUNCTION_MUSIC_ARTIST_CLUSTERS',
        search_expansion: 'ANALYTICS_AI_FUNCTION_SEARCH_EXPANSION',
        assistant_chat: 'ANALYTICS_AI_FUNCTION_ASSISTANT_CHAT',
        assistant_agent: 'ANALYTICS_AI_FUNCTION_ASSISTANT_AGENT',
        email_classification: 'ANALYTICS_AI_FUNCTION_EMAIL_CLASSIFICATION',
        email_summary: 'ANALYTICS_AI_FUNCTION_EMAIL_SUMMARY',
        analytics_insights: 'ANALYTICS_AI_FUNCTION_ANALYTICS_INSIGHTS',
        unspecified: 'ANALYTICS_AI_FUNCTION_UNSPECIFIED',
    })
);

export const getAnalyticsAIFunctionLabelKey = (functionName: string): string =>
    aiFunctionLabelKeys.get(functionName) ?? 'ANALYTICS_AI_FUNCTION_OTHER';
