import JobDetail from '@/components/jobs/JobDetail';
import useI18n from '@/components/i18n/provider/i18nContext';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';

const JobDetailPage = () => {
    const { t } = useI18n();

    return (
        <PageContainer>
            <PageHeader title={t('JOB_DETAIL_PAGE_TITLE')} />
            <JobDetail />
        </PageContainer>
    );
};

export default JobDetailPage;
