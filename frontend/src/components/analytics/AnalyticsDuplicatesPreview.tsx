import { Link as RouterLink } from 'react-router-dom';
import { Link, List, ListItem, Typography } from '@mui/material';
import { buildFilesUrl } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import { useAnalyticsBlockQuery } from '@/components/analytics/useAnalyticsBlockQuery';
import { getDuplicateGroupsPage } from '@/service/analytics';
import { useFormatSize } from '@/shared/hooks/useFormatSize';

const overviewDuplicateGroupsCount = 3;

const fetchOverviewDuplicateGroups = async () => {
    const groupsPage = await getDuplicateGroupsPage({
        page: 1,
        pageSize: overviewDuplicateGroupsCount,
    });
    return groupsPage?.items ?? [];
};

const AnalyticsDuplicatesPreview = () => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const groupsBlock = useAnalyticsBlockQuery({
        queryKey: ['analytics', 'duplicate-groups-overview'],
        fetchBlock: fetchOverviewDuplicateGroups,
    });
    const groups = groupsBlock.data ?? [];

    return (
        <AnalyticsSection
            title={t('ANALYTICS_COPIES')}
            loading={groupsBlock.status === 'pending'}
            errorKey={groupsBlock.status === 'error' ? 'ANALYTICS_ERROR_LOAD_BLOCK' : undefined}
            errorMessage={groupsBlock.errorMessage}
            onRetry={groupsBlock.retry}
            empty={groupsBlock.status === 'success' && groups.length === 0}
            emptyKey="ANALYTICS_DUPLICATES_EMPTY"
        >
            {groups.map((group) => (
                <div key={group.signature}>
                    <Typography variant="subtitle2">
                        {t('ANALYTICS_DUPLICATES_GROUP_SUMMARY', {
                            copies: String(group.copies),
                            size: formatSize(group.size_bytes),
                            reclaimable: formatSize(group.reclaimable_size),
                        })}
                    </Typography>
                    <List dense disablePadding>
                        {(group.files ?? []).map((copy) => (
                            <ListItem key={copy.id} disableGutters>
                                <Link component={RouterLink} to={buildFilesUrl(copy.path)}>
                                    {copy.path}
                                </Link>
                            </ListItem>
                        ))}
                    </List>
                </div>
            ))}
        </AnalyticsSection>
    );
};

export default AnalyticsDuplicatesPreview;
