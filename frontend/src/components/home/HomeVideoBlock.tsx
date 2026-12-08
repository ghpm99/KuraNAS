import { appRoutes, getVideoRoute } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getApiV1BaseUrl } from '@/service/apiUrl';
import type { VideoContinueItemDto } from '@/service/videoPlayback';
import { LinearProgress } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import HomeBlock from './HomeBlock';
import styles from './HomeScreen.module.css';
import useHomeVideoBlock from './useHomeVideoBlock';

const buildPlayerPath = ({ video, playlist_id }: VideoContinueItemDto) => {
    const playerPath = `${appRoutes.videoPlayerBase}/${video.id}`;
    return playlist_id ? `${playerPath}?playlist=${playlist_id}` : playerPath;
};

const HomeVideoBlock = () => {
    const { t } = useI18n();
    const { continueVideos, isLoading, failure } = useHomeVideoBlock();

    const buildSubtitle = ({ video, season, episode, series_name }: VideoContinueItemDto) => {
        if (!series_name) {
            return video.parent_path;
        }
        if (episode == null) {
            return video.name;
        }
        if (season == null) {
            return t('HOME_VIDEO_EPISODE_LABEL_NO_SEASON', { episode: String(episode) });
        }
        return t('HOME_VIDEO_EPISODE_LABEL', { season: String(season), episode: String(episode) });
    };

    return (
        <HomeBlock
            title={t('VIDEO_CONTINUE_WATCHING')}
            description={t('HOME_VIDEO_DESCRIPTION')}
            linkLabel={t('HOME_VIEW_ALL')}
            linkAccessibleName={t('HOME_VIEW_ALL_OF', { section: t('VIDEO_CONTINUE_WATCHING') })}
            linkTo={getVideoRoute('continue')}
            isLoading={isLoading}
            failure={failure}
            isEmpty={continueVideos.length === 0}
            emptyMessage={t('HOME_VIDEO_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_VIDEOS'), to: appRoutes.videos }}
            skeletonCount={1}
            skeletonVariant="rounded"
            skeletonHeight={160}
            className={styles.videoPanel}
        >
            <div className={styles.videoList}>
                {continueVideos.map(({ item, progressPercent }) => (
                    <RouterLink
                        key={item.video.id}
                        className={styles.videoCard}
                        to={buildPlayerPath(item)}
                        state={{ from: appRoutes.home }}
                    >
                        <img
                            className={styles.videoCardImage}
                            src={`${getApiV1BaseUrl()}/files/video-thumbnail/${item.video.id}?width=400&height=225`}
                            alt={item.video.name}
                        />
                        <div className={styles.videoCardBody}>
                            <h3 className={styles.videoCardTitle}>
                                {item.series_name ?? item.video.name}
                            </h3>
                            <p className={styles.videoCardMeta}>{buildSubtitle(item)}</p>
                            <LinearProgress
                                variant="determinate"
                                value={progressPercent}
                                className={styles.progress}
                            />
                        </div>
                    </RouterLink>
                ))}
            </div>
        </HomeBlock>
    );
};

export default HomeVideoBlock;
