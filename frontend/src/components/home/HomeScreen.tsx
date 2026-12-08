import { Button } from '@mui/material';
import { useIsFetching, useQueryClient } from '@tanstack/react-query';
import { RefreshCw } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import HomeFavoritesBlock from './HomeFavoritesBlock';
import HomeImagesBlock from './HomeImagesBlock';
import HomeMusicBlock from './HomeMusicBlock';
import HomeRecentFilesBlock from './HomeRecentFilesBlock';
import styles from './HomeScreen.module.css';
import HomeShortcutsBlock from './HomeShortcutsBlock';
import HomeStatusBlock from './HomeStatusBlock';
import HomeVideoBlock from './HomeVideoBlock';

const homeQueryKeyRoot = ['home'];

const HomeScreen = () => {
    const { t } = useI18n();
    const queryClient = useQueryClient();
    const isRefreshingHome = useIsFetching({ queryKey: homeQueryKeyRoot }) > 0;
    const reloadHome = () => {
        void queryClient.invalidateQueries({ queryKey: homeQueryKeyRoot });
    };

    return (
        <PageContainer>
            <PageHeader
                title={t('HOME_PAGE_TITLE')}
                subtitle={t('HOME_PAGE_DESCRIPTION')}
                actions={
                    <Button
                        size="small"
                        variant="outlined"
                        startIcon={<RefreshCw size={16} />}
                        onClick={reloadHome}
                        disabled={isRefreshingHome}
                    >
                        {t('HOME_RELOAD')}
                    </Button>
                }
            />

            <div className={styles.contentGrid}>
                <HomeVideoBlock />
                <HomeMusicBlock />
                <HomeImagesBlock />
                <HomeRecentFilesBlock />
                <HomeFavoritesBlock />
                <HomeStatusBlock />
                <HomeShortcutsBlock />
            </div>
        </PageContainer>
    );
};

export default HomeScreen;
