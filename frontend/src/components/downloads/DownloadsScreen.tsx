import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import { Button, CircularProgress } from '@mui/material';
import DownloadCard from './DownloadCard';
import styles from './DownloadsScreen.module.css';
import { useDownloadsScreen } from './useDownloadsScreen';

const DownloadsScreen = () => {
    const {
        t,
        items,
        isRecommendedForDevice,
        isLoading,
        isError,
        isEmpty,
        errorMessage,
        retry,
        copiedChecksumItemId,
        copyChecksum,
        formatSize,
        buildDownloadHref,
    } = useDownloadsScreen();

    return (
        <PageContainer>
            <PageHeader
                title={t('DOWNLOADS_PAGE_TITLE')}
                subtitle={t('DOWNLOADS_PAGE_DESCRIPTION')}
            />

            {isLoading && (
                <div className={styles.state}>
                    <CircularProgress size={20} />
                    <span>{t('DOWNLOADS_LOADING')}</span>
                </div>
            )}

            {isError && (
                <div className={styles.stateError} role="alert">
                    <span>{errorMessage}</span>
                    <Button variant="outlined" onClick={retry}>
                        {t('DOWNLOADS_RETRY')}
                    </Button>
                </div>
            )}

            {isEmpty && (
                <div className={styles.state}>
                    <p>{t('DOWNLOADS_EMPTY')}</p>
                    <p>{t('DOWNLOADS_EMPTY_EXPLANATION')}</p>
                </div>
            )}

            {!isLoading && !isError && items.length > 0 && (
                <div className={styles.grid}>
                    {items.map((item) => (
                        <DownloadCard
                            key={item.id}
                            item={item}
                            t={t}
                            formatSize={formatSize}
                            downloadHref={buildDownloadHref(item)}
                            isChecksumCopied={copiedChecksumItemId === item.id}
                            onCopyChecksum={() => void copyChecksum(item)}
                            isRecommendedForDevice={isRecommendedForDevice(item)}
                        />
                    ))}
                </div>
            )}
        </PageContainer>
    );
};

export default DownloadsScreen;
