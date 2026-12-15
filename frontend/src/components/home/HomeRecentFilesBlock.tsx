import { appRoutes, getFilesRecentlyChangedRoute } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import HomeBlock from './HomeBlock';
import HomeFileListCard from './HomeFileListCard';
import styles from './HomeScreen.module.css';
import useHomeOpenFile from './useHomeOpenFile';
import useHomeRecentFilesBlock from './useHomeRecentFilesBlock';

const HomeRecentFilesBlock = () => {
    const { t } = useI18n();
    const openFile = useHomeOpenFile();
    const { recentFiles, isLoading, failure } = useHomeRecentFilesBlock();

    return (
        <HomeBlock
            title={t('RECENT_FILES')}
            description={t('HOME_RECENT_DESCRIPTION')}
            linkLabel={t('HOME_VIEW_ALL')}
            linkAccessibleName={t('HOME_VIEW_ALL_OF', { section: t('RECENT_FILES') })}
            linkTo={getFilesRecentlyChangedRoute()}
            isLoading={isLoading}
            failure={failure}
            isEmpty={recentFiles.length === 0}
            emptyMessage={t('HOME_RECENT_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_FILES'), to: appRoutes.files }}
        >
            <div className={styles.recentList}>
                {recentFiles.map((file) => (
                    <HomeFileListCard key={file.id} file={file} onClick={() => openFile(file)} />
                ))}
            </div>
        </HomeBlock>
    );
};

export default HomeRecentFilesBlock;
