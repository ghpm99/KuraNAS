import { appRoutes } from '@/app/routes';
import useMediaOpener from '@/components/hooks/useMediaOpener/useMediaOpener';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getApiV1BaseUrl } from '@/service/apiUrl';
import type { ImageLibraryItem } from '@/types/imageLibrary';
import { formatDate } from '@/utils';
import HomeBlock from './HomeBlock';
import styles from './HomeScreen.module.css';
import useHomeImagesBlock from './useHomeImagesBlock';

const imageThumbnailUrl = (imageId: number) =>
    `${getApiV1BaseUrl()}/files/thumbnail/${imageId}?width=480&height=360`;

const toOpenableImage = (image: ImageLibraryItem) => ({
    id: image.file_id,
    name: image.name,
    format: image.format,
    path: image.path,
});

const HomeImagesBlock = () => {
    const { t } = useI18n();
    const { openMediaItem } = useMediaOpener();
    const { recentImages, isLoading, failure } = useHomeImagesBlock();

    return (
        <HomeBlock
            title={t('HOME_RECENT_PHOTOS')}
            description={t('HOME_IMAGES_DESCRIPTION')}
            linkLabel={t('HOME_VIEW_ALL')}
            linkAccessibleName={t('HOME_VIEW_ALL_OF', { section: t('HOME_RECENT_PHOTOS') })}
            linkTo={appRoutes.images}
            isLoading={isLoading}
            failure={failure}
            isEmpty={recentImages.length === 0}
            emptyMessage={t('HOME_IMAGES_EMPTY')}
            emptyAction={{ label: t('HOME_EMPTY_ACTION_IMAGES'), to: appRoutes.images }}
            skeletonVariant="rounded"
            skeletonHeight={132}
        >
            <div className={styles.imageGrid}>
                {recentImages.map((image) => (
                    <button
                        key={image.file_id}
                        type="button"
                        className={styles.imageCard}
                        onClick={() => openMediaItem(toOpenableImage(image))}
                        aria-label={t('IMAGES_OPEN_IMAGE_ARIA', { name: image.name })}
                    >
                        <img
                            src={imageThumbnailUrl(image.file_id)}
                            alt={image.name}
                            className={styles.imageCardImage}
                            loading="lazy"
                        />
                        <div className={styles.imageCardOverlay}>
                            <strong>{image.name}</strong>
                            <span>{formatDate(image.created_at)}</span>
                        </div>
                    </button>
                ))}
            </div>
        </HomeBlock>
    );
};

export default HomeImagesBlock;
