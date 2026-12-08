import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import HomeBlock from './HomeBlock';
import HomeFileListCard from './HomeFileListCard';
import styles from './HomeScreen.module.css';
import useHomeFavoritesBlock from './useHomeFavoritesBlock';
import useHomeOpenFile from './useHomeOpenFile';

const HomeFavoritesBlock = () => {
    const { t } = useI18n();
    const openFile = useHomeOpenFile();
    const { favoriteItems, isLoading, failure } = useHomeFavoritesBlock();

    return (
        <HomeBlock
            title={t('STARRED_FILES')}
            description={t('HOME_FAVORITES_DESCRIPTION')}
            linkLabel={t('HOME_VIEW_ALL')}
            linkAccessibleName={t('HOME_VIEW_ALL_OF', { section: t('STARRED_FILES') })}
            linkTo={appRoutes.favorites}
            isLoading={isLoading}
            failure={failure}
            isEmpty={favoriteItems.length === 0}
            emptyMessage={t('HOME_FAVORITES_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_FAVORITES'), to: appRoutes.files }}
        >
            <div className={styles.recentList}>
                {favoriteItems.map((file) => (
                    <HomeFileListCard key={file.id} file={file} onClick={() => openFile(file)} />
                ))}
            </div>
        </HomeBlock>
    );
};

export default HomeFavoritesBlock;
