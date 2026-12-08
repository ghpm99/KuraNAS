import useI18n from '@/components/i18n/provider/i18nContext';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import HomeFavoritesBlock from './HomeFavoritesBlock';
import HomeImagesBlock from './HomeImagesBlock';
import HomeMusicBlock from './HomeMusicBlock';
import HomeRecentFilesBlock from './HomeRecentFilesBlock';
import styles from './HomeScreen.module.css';
import HomeStatusBlock from './HomeStatusBlock';
import HomeVideoBlock from './HomeVideoBlock';

const HomeScreen = () => {
    const { t } = useI18n();

    return (
        <PageContainer>
            <PageHeader title={t('HOME_PAGE_TITLE')} subtitle={t('HOME_PAGE_DESCRIPTION')} />

            <div className={styles.contentGrid}>
                <HomeRecentFilesBlock />
                <HomeImagesBlock />
                <HomeFavoritesBlock />
                <HomeMusicBlock />
                <HomeVideoBlock />
                <HomeStatusBlock />
            </div>
        </PageContainer>
    );
};

export default HomeScreen;
