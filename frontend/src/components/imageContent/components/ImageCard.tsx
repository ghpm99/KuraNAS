import type { MouseEvent, PointerEvent } from 'react';
import { Star } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import type { ImageLibraryItem } from '@/types/imageLibrary';
import { isPortraitImage } from '../imageRowsHeight';
import { GRID_THUMBNAIL_SIZE, thumbnailUrl } from '../imageThumbnailSources';
import styles from '../ImageContent.module.css';

type ImageCardProps = {
    image: ImageLibraryItem;
    isSelected: boolean;
    isSelectable: boolean;
    onClick: (event: MouseEvent) => void;
    onCheckboxClick: (event: MouseEvent) => void;
    onPressStart: (event: PointerEvent) => void;
    onPressEnd: () => void;
    onToggleStar: () => void;
};

const imageMetadataSummary = (
    image: ImageLibraryItem,
    formatSize: (size: number) => string
): string => {
    const format = image.format ? `${image.format.replace(/^\./, '')} - ` : '';
    return `${format}${formatSize(image.size)}`;
};

const orientationClassOf = (image: ImageLibraryItem) =>
    isPortraitImage(image) ? styles.portrait : styles.landscape;

export default function ImageCard({
    image,
    isSelected,
    isSelectable,
    onClick,
    onCheckboxClick,
    onPressStart,
    onPressEnd,
    onToggleStar,
}: ImageCardProps) {
    const { t } = useI18n();
    const formatSize = useFormatSize();

    return (
        <div
            className={`${styles.photoCard} ${orientationClassOf(image)} ${
                isSelected ? styles.photoCardSelected : ''
            }`}
        >
            <button
                type="button"
                className={styles.photoButton}
                onClick={onClick}
                onPointerDown={onPressStart}
                onPointerUp={onPressEnd}
                onPointerLeave={onPressEnd}
                onPointerCancel={onPressEnd}
                onContextMenu={(event) => {
                    if (isSelectable) {
                        event.preventDefault();
                    }
                }}
                aria-label={t('IMAGES_OPEN_IMAGE_ARIA', { name: image.name })}
            >
                <img
                    className={styles.thumbnail}
                    src={thumbnailUrl(image.file_id, GRID_THUMBNAIL_SIZE)}
                    alt={image.name}
                    loading="lazy"
                />
                <span className={styles.photoOverlay}>
                    <span className={styles.photoName}>{image.name}</span>
                    <span>{imageMetadataSummary(image, formatSize)}</span>
                </span>
            </button>
            {isSelectable && (
                <input
                    type="checkbox"
                    className={styles.selectCheckbox}
                    checked={isSelected}
                    readOnly
                    aria-label={t('IMAGES_SELECT_IMAGE_ARIA', {
                        name: image.name,
                    })}
                    onClick={onCheckboxClick}
                />
            )}
            <button
                type="button"
                className={
                    image.starred
                        ? `${styles.starButton} ${styles.starButtonActive}`
                        : styles.starButton
                }
                aria-pressed={image.starred}
                aria-label={
                    image.starred
                        ? t('IMAGES_STAR_REMOVE_ARIA', { name: image.name })
                        : t('IMAGES_STAR_ADD_ARIA', { name: image.name })
                }
                onClick={onToggleStar}
            >
                <Star size={16} fill={image.starred ? 'currentColor' : 'none'} />
            </button>
        </div>
    );
}
