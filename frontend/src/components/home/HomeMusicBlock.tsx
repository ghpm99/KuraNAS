import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import CoverArt from '@/features/music/components/CoverArt';
import { getTrackCoverUrl } from '@/service/musicCover';
import { getMusicArtist, getMusicTitle } from '@/utils/music';
import { formatDate } from '@/utils';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import { Music } from 'lucide-react';
import { Button, Chip, LinearProgress } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import HomeBlock from './HomeBlock';
import HomeBlockError from './HomeBlockError';
import styles from './HomeScreen.module.css';
import useHomeMusicBlock from './useHomeMusicBlock';

const HomeMusicBlock = () => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const {
        resume,
        isLoading,
        blockFailure,
        positionFailure,
        recentTracks,
        canPlayRecentTracks,
        playRecentTrack,
        togglePlayback,
    } = useHomeMusicBlock();

    const title = resume?.track.metadata?.title || resume?.track.name || '';
    const artist = resume?.track.metadata?.artist || t('HOME_UNKNOWN_ARTIST');

    return (
        <HomeBlock
            title={t('HOME_CONTINUE_LISTENING')}
            description={t('HOME_MUSIC_DESCRIPTION')}
            linkLabel={t('HOME_VIEW_ALL')}
            linkAccessibleName={t('HOME_VIEW_ALL_OF', { section: t('HOME_CONTINUE_LISTENING') })}
            linkTo={appRoutes.music}
            isLoading={isLoading}
            failure={blockFailure}
            isEmpty={!resume && recentTracks.length === 0}
            emptyMessage={t('HOME_MUSIC_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_MUSIC'), to: appRoutes.music }}
            skeletonCount={1}
            skeletonVariant="rounded"
            skeletonHeight={180}
            className={styles.musicPanel}
        >
            {!resume && recentTracks.length > 0 ? (
                <ul className={styles.recentTracks}>
                    {recentTracks.map((track, index) => {
                        const trackTitle = getMusicTitle(track);
                        return (
                            <li key={track.id} className={styles.recentTrack}>
                                <div className={styles.recentTrackCover}>
                                    <CoverArt
                                        src={getTrackCoverUrl(track.id, 128)}
                                        fallback={<Music size={24} opacity={0.5} />}
                                    />
                                </div>
                                <div className={styles.recentTrackText}>
                                    <span className={styles.mediaTitle}>{trackTitle}</span>
                                    <span className={styles.mediaSubtitle}>
                                        {getMusicArtist(track, t('HOME_UNKNOWN_ARTIST'))}
                                    </span>
                                </div>
                                {canPlayRecentTracks ? (
                                    <Button
                                        variant="contained"
                                        size="small"
                                        aria-label={t('MUSIC_HOME_PLAY_TRACK', {
                                            name: trackTitle,
                                        })}
                                        onClick={() => playRecentTrack(index)}
                                    >
                                        {t('MUSIC_HOME_PLAY_NOW')}
                                    </Button>
                                ) : (
                                    <Button
                                        component={RouterLink}
                                        to={appRoutes.music}
                                        variant="outlined"
                                        size="small"
                                    >
                                        {t('NAV_MUSIC')}
                                    </Button>
                                )}
                            </li>
                        );
                    })}
                </ul>
            ) : null}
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
                    {togglePlayback ? (
                        <Button variant="contained" onClick={togglePlayback}>
                            {resume.isPlaying ? t('PLAYER_ARIA_PAUSE') : t('HOME_RESUME_ACTION')}
                        </Button>
                    ) : (
                        <Button component={RouterLink} to={appRoutes.music} variant="contained">
                            {t('HOME_RESUME_ACTION')}
                        </Button>
                    )}
                </div>
            ) : null}
        </HomeBlock>
    );
};

export default HomeMusicBlock;
