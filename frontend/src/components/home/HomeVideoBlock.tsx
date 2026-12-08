import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getApiV1BaseUrl } from '@/service/apiUrl';
import { Button, Chip, LinearProgress, Skeleton } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import HomeBlock from './HomeBlock';
import HomeBlockError from './HomeBlockError';
import styles from './HomeScreen.module.css';
import useHomeVideoBlock from './useHomeVideoBlock';

const HomeVideoBlock = () => {
    const { t } = useI18n();
    const {
        continueItems,
        resume,
        isLoading,
        isContinueLoading,
        isResumeLoading,
        continueFailure,
        resumeFailure,
        blockFailure,
    } = useHomeVideoBlock();

    const listedItems = resume
        ? continueItems.filter((item) => item.video.id !== resume.video.id)
        : continueItems;
    const isNothingToShow =
        !isContinueLoading &&
        !isResumeLoading &&
        !continueFailure &&
        !resumeFailure &&
        !resume &&
        continueItems.length === 0;

    const renderResume = () => {
        if (isResumeLoading) {
            return <Skeleton variant="rounded" height={220} />;
        }
        if (resumeFailure) {
            return (
                <HomeBlockError
                    sectionName={t('HOME_VIDEO_RESUME_SECTION')}
                    failure={resumeFailure}
                />
            );
        }
        if (!resume) {
            return null;
        }

        return (
            <article className={styles.videoHeroCard}>
                <img
                    className={styles.videoHeroImage}
                    src={`${getApiV1BaseUrl()}/files/video-thumbnail/${resume.video.id}?width=960&height=540`}
                    alt={resume.video.name}
                />
                <div className={styles.videoHeroOverlay}>
                    <div>
                        <Chip size="small" label={t('VIDEO_CONTINUE_BADGE_RESUME')} />
                        <h3 className={styles.mediaTitle}>{resume.video.name}</h3>
                        <p className={styles.mediaSubtitle}>{resume.video.parent_path}</p>
                    </div>
                    <div className={styles.videoHeroFooter}>
                        <LinearProgress
                            variant="determinate"
                            value={resume.progressPercent}
                            className={styles.progress}
                        />
                        <Button
                            component={RouterLink}
                            to={`${appRoutes.videoPlayerBase}/${resume.video.id}${resume.playlistId ? `?playlist=${resume.playlistId}` : ''}`}
                            state={{ from: appRoutes.home }}
                            variant="contained"
                        >
                            {t('HOME_RESUME_ACTION')}
                        </Button>
                    </div>
                </div>
            </article>
        );
    };

    const renderContinueList = () => {
        if (isContinueLoading) {
            return <Skeleton variant="rounded" height={120} />;
        }
        if (continueFailure) {
            return (
                <HomeBlockError
                    sectionName={t('VIDEO_CONTINUE_WATCHING')}
                    failure={continueFailure}
                />
            );
        }

        return (
            <div className={styles.videoList}>
                {listedItems.map((item) => (
                    <RouterLink
                        key={item.video.id}
                        className={styles.videoCard}
                        to={`${appRoutes.videoPlayerBase}/${item.video.id}`}
                        state={{ from: appRoutes.home }}
                    >
                        <img
                            className={styles.videoCardImage}
                            src={`${getApiV1BaseUrl()}/files/video-thumbnail/${item.video.id}?width=400&height=225`}
                            alt={item.video.name}
                        />
                        <div className={styles.videoCardBody}>
                            <h3 className={styles.videoCardTitle}>{item.video.name}</h3>
                            <p className={styles.videoCardMeta}>{item.video.parent_path}</p>
                            <LinearProgress
                                variant="determinate"
                                value={item.progress_pct}
                                className={styles.progress}
                            />
                        </div>
                    </RouterLink>
                ))}
            </div>
        );
    };

    return (
        <HomeBlock
            title={t('VIDEO_CONTINUE_WATCHING')}
            description={t('HOME_VIDEO_DESCRIPTION')}
            linkLabel={t('NAV_VIDEOS')}
            linkTo={appRoutes.videos}
            isLoading={isLoading}
            failure={blockFailure}
            isEmpty={isNothingToShow}
            emptyMessage={t('HOME_VIDEO_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_VIDEOS'), to: appRoutes.videos }}
            skeletonCount={1}
            skeletonVariant="rounded"
            skeletonHeight={220}
            className={styles.videoPanel}
        >
            <div className={styles.videoStack}>
                {renderResume()}
                {renderContinueList()}
            </div>
        </HomeBlock>
    );
};

export default HomeVideoBlock;
