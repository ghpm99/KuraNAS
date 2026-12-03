import { Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { getAnalyticsAIFunctionLabelKey } from '@/components/analytics/analyticsAIFunctionLabelKey';
import { useAnalyticsAIUsageBlock } from '@/components/analytics/useAnalyticsAIUsageBlock';
import type { AIUsageGroup } from '@/types/analytics';

interface AIUsageGroupTableProps {
    titleKey: string;
    nameColumnKey: string;
    groups: AIUsageGroup[];
    resolveName: (groupName: string) => string;
    formatLatency: (latencyMs: number) => string;
}

const AIUsageGroupTable = ({
    titleKey,
    nameColumnKey,
    groups,
    resolveName,
    formatLatency,
}: AIUsageGroupTableProps) => {
    const { t } = useI18n();

    return (
        <>
            <Typography variant="subtitle2" sx={{ mt: 2 }}>
                {t(titleKey)}
            </Typography>
            <Table size="small">
                <TableHead>
                    <TableRow>
                        <TableCell>{t(nameColumnKey)}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_AI_USAGE_CALLS')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_AI_USAGE_FAILURES')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_AI_USAGE_TOKENS')}</TableCell>
                        <TableCell align="right">{t('ANALYTICS_AI_USAGE_LATENCY')}</TableCell>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {groups.map((group) => (
                        <TableRow key={group.name} hover>
                            <TableCell>{resolveName(group.name)}</TableCell>
                            <TableCell align="right">{group.total.toLocaleString()}</TableCell>
                            <TableCell align="right">{group.failure.toLocaleString()}</TableCell>
                            <TableCell align="right">
                                {group.total_tokens.toLocaleString()}
                            </TableCell>
                            <TableCell align="right">
                                {formatLatency(group.avg_latency_ms)}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </>
    );
};

const AnalyticsAIUsage = () => {
    const { t } = useI18n();
    const aiUsageBlock = useAnalyticsAIUsageBlock();
    const aiUsage = aiUsageBlock.data;
    const formatLatency = (latencyMs: number) =>
        t('ANALYTICS_AI_USAGE_LATENCY_VALUE', { value: Math.round(latencyMs).toLocaleString() });

    return (
        <AnalyticsSection
            title={t('ANALYTICS_AI_USAGE_TITLE')}
            loading={aiUsageBlock.status === 'pending'}
            errorKey={aiUsageBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={aiUsageBlock.errorMessage}
            onRetry={aiUsageBlock.retry}
            empty={aiUsageBlock.status === 'success' && (!aiUsage || aiUsage.total === 0)}
            emptyKey="ANALYTICS_AI_USAGE_EMPTY"
        >
            {aiUsage ? (
                <>
                    <Typography>
                        {t('ANALYTICS_AI_USAGE_SUMMARY', {
                            total: aiUsage.total.toLocaleString(),
                            success: aiUsage.success.toLocaleString(),
                            failure: aiUsage.failure.toLocaleString(),
                            tokens: aiUsage.total_tokens.toLocaleString(),
                            latency: formatLatency(aiUsage.avg_latency_ms),
                        })}
                    </Typography>
                    <AIUsageGroupTable
                        titleKey="ANALYTICS_AI_USAGE_BY_PROVIDER"
                        nameColumnKey="ANALYTICS_AI_USAGE_PROVIDER"
                        groups={aiUsage.by_provider ?? []}
                        resolveName={(providerName) => providerName}
                        formatLatency={formatLatency}
                    />
                    <AIUsageGroupTable
                        titleKey="ANALYTICS_AI_USAGE_BY_FUNCTION"
                        nameColumnKey="ANALYTICS_AI_USAGE_FUNCTION"
                        groups={aiUsage.by_function ?? []}
                        resolveName={(functionName) => t(getAnalyticsAIFunctionLabelKey(functionName))}
                        formatLatency={formatLatency}
                    />
                </>
            ) : null}
        </AnalyticsSection>
    );
};

export default AnalyticsAIUsage;
