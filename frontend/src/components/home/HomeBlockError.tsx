import ErrorState from '@/components/errorState/errorState';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { HomeQueryFailure } from './homeQueryFailure';

interface HomeBlockErrorProps {
    sectionName: string;
    failure: HomeQueryFailure;
}

const HomeBlockError = ({ sectionName, failure }: HomeBlockErrorProps) => {
    const { t } = useI18n();

    return (
        <ErrorState
            title={t('HOME_BLOCK_LOAD_ERROR', { section: sectionName })}
            backendMessage={failure.message ?? t('CONNECTION_BANNER_UNAVAILABLE')}
            onRetry={failure.retry}
        />
    );
};

export default HomeBlockError;
