import type { MouseEvent } from 'react';
import { CalendarDays } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { ImageLibraryItem } from '@/types/imageLibrary';
import type { ImageDateGroup } from '../imageDateGroups';
import { useLongPress } from '../useLongPress';
import type { ImageSelection, MonthSelectionState } from '../useImageSelection';
import { useGridColumns } from '../useGridColumns';
import ImageCard from './ImageCard';
import ImageRowsWindow from './ImageRowsWindow';
import styles from '../ImageContent.module.css';

type ImageGroupsGridProps = {
    groups: ImageDateGroup[];
    onOpenImage: (fileId: number) => void;
    onToggleStar: (fileId: number, wasStarred: boolean) => void;
    selection?: ImageSelection;
};

type MonthCheckboxProps = {
    label: string;
    state: MonthSelectionState;
    onToggle: () => void;
};

const MonthCheckbox = ({ label, state, onToggle }: MonthCheckboxProps) => {
    const { t } = useI18n();
    return (
        <input
            type="checkbox"
            className={styles.monthCheckbox}
            checked={state === 'all'}
            ref={(element) => {
                if (element) {
                    element.indeterminate = state === 'partial';
                }
            }}
            onChange={onToggle}
            aria-label={t('IMAGES_SELECT_MONTH_ARIA', { month: label })}
        />
    );
};

export default function ImageGroupsGrid({
    groups = [],
    onOpenImage,
    onToggleStar,
    selection,
}: ImageGroupsGridProps) {
    const { t } = useI18n();
    const { gridContainerRef, columnCount, columnWidth } = useGridColumns();
    const hasSelection = selection?.hasSelection ?? false;
    const loadedImages = groups.flatMap((group) => group.items);
    const { startLongPress, cancelLongPress, consumeFiredLongPress } = useLongPress(
        (image: ImageLibraryItem) => selection?.toggle(image)
    );

    const handleImageClick = (event: MouseEvent, image: ImageLibraryItem) => {
        if (consumeFiredLongPress()) {
            return;
        }
        if (!selection) {
            onOpenImage(image.file_id);
            return;
        }
        if (event.shiftKey) {
            selection.selectRange(image, loadedImages);
            return;
        }
        if (event.ctrlKey || event.metaKey || selection.hasSelection) {
            selection.toggle(image);
            return;
        }
        onOpenImage(image.file_id);
    };

    const handleCheckboxClick = (event: MouseEvent, image: ImageLibraryItem) => {
        if (event.shiftKey) {
            selection?.selectRange(image, loadedImages);
            return;
        }
        selection?.toggle(image);
    };

    const renderCard = (image: ImageLibraryItem) => (
        <ImageCard
            key={image.file_id}
            image={image}
            isSelected={selection?.isSelected(image.file_id) ?? false}
            isSelectable={selection !== undefined}
            onClick={(event) => handleImageClick(event, image)}
            onCheckboxClick={(event) => handleCheckboxClick(event, image)}
            onPressStart={(event) => startLongPress(event, image)}
            onPressEnd={cancelLongPress}
            onToggleStar={() => onToggleStar(image.file_id, image.starred)}
        />
    );

    return (
        <div
            ref={gridContainerRef}
            className={`${styles.sections} ${hasSelection ? styles.selectionActive : ''}`}
        >
            {groups.map((group, groupIndex) => (
                <section key={group.key} className={styles.group} data-month-key={group.key}>
                    {group.label && (
                        <header className={styles.groupHeader}>
                            {selection && (
                                <MonthCheckbox
                                    label={group.label}
                                    state={selection.readMonthSelectionState(group.items)}
                                    onToggle={() => selection.toggleMonth(group.items)}
                                />
                            )}
                            <CalendarDays size={16} />
                            <h3>{group.label}</h3>
                            <span>
                                {t('IMAGES_PHOTOS_COUNT', {
                                    count: String(group.totalCount ?? group.items.length),
                                })}
                            </span>
                        </header>
                    )}
                    <ImageRowsWindow
                        items={group.items}
                        columnCount={columnCount}
                        columnWidth={columnWidth}
                        isAtGalleryStart={groupIndex === 0}
                        renderItem={renderCard}
                    />
                </section>
            ))}
        </div>
    );
}
