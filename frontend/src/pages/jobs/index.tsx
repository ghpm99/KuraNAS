import useI18n from '@/components/i18n/provider/i18nContext';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';

const JobsPage = () => {
    const { t } = useI18n();

    return (
        <PageContainer>
            <PageHeader title={t('JOBS_PAGE_TITLE')} subtitle={t('JOBS_PAGE_DESCRIPTION')} />
        </PageContainer>
    );
};

export default JobsPage;
