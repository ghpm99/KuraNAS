import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { formatDate, formatSize } from '@/utils';
import { Button, Chip, LinearProgress } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import HomeBlock from './HomeBlock';
import HomeBlockError from './HomeBlockError';
import styles from './HomeScreen.module.css';
import useHomeMusicBlock from './useHomeMusicBlock';

const HomeMusicBlock = () => {
    const { t } = useI18n();
    const { resume, isLoading, blockFailure, positionFailure } = useHomeMusicBlock();

    const title = resume?.track.metadata?.title || resume?.track.name || '';
    const artist = resume?.track.metadata?.artist || t('HOME_UNKNOWN_ARTIST');

    return (
        <HomeBlock
            title={t('MUSIC_NOW_PLAYING')}
            description={t('HOME_MUSIC_DESCRIPTION')}
            linkLabel={t('NAV_MUSIC')}
            linkTo={appRoutes.music}
            isLoading={isLoading}
            failure={blockFailure}
            isEmpty={!resume}
            emptyMessage={t('HOME_MUSIC_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_MUSIC'), to: appRoutes.music }}
            skeletonCount={1}
            skeletonVariant="rounded"
            skeletonHeight={180}
            className={styles.musicPanel}
        >
            {resume ? (
                <div className={styles.mediaCard}>
                    <div className={styles.mediaHeader}>
                        <div>
                            <h3 className={styles.mediaTitle}>{title}</h3>
                            <p className={styles.mediaSubtitle}>{artist}</p>
                        </div>
                        <Chip
                            size="small"
                            color={resume.isPlaying ? 'primary' : 'default'}
                            label={resume.isPlaying ? t('IN_PROGRESS') : t('HOME_RESUME_ACTION')}
                        />
                    </div>
                    <div className={styles.mediaMeta}>
                        <span>{formatSize(resume.track.size)}</span>
                        <span>{t('HOME_QUEUE_COUNT', { count: String(resume.queueCount) })}</span>
                    </div>
                    <LinearProgress
                        variant="determinate"
                        value={resume.progressPercent}
                        className={styles.progress}
                    />
                    <div className={styles.mediaMeta}>
                        <span>{formatDate(resume.track.updated_at)}</span>
                        <span>{Math.round(resume.progressPercent)}%</span>
                    </div>
                    {positionFailure ? (
                        <HomeBlockError
                            sectionName={t('HOME_MUSIC_POSITION_SECTION')}
                            failure={positionFailure}
                        />
                    ) : null}
                    <Button component={RouterLink} to={appRoutes.music} variant="contained">
                        {t('HOME_RESUME_ACTION')}
                    </Button>
                </div>
            ) : null}
        </HomeBlock>
    );
};

export default HomeMusicBlock;
