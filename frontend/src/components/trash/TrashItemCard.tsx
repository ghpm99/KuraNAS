import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import type { TrashItem } from '@/types/trash';
import { Button, Checkbox, Chip } from '@mui/material';
import { ArchiveRestore, File, Folder, Trash2 } from 'lucide-react';
import styles from './TrashScreen.module.css';
import { daysUntilExpiry, trashItemName, trashItemOriginFolder } from './trashItemPresentation';

type TrashItemCardProps = {
    item: TrashItem;
    isBusy: boolean;
    isSelected: boolean;
    onToggleSelection: (item: TrashItem) => void;
    onRestore: (itemId: number) => void;
    onDeleteForever: (itemId: number) => void;
};

const expiryLabel = (
    remainingDays: number,
    t: (key: string, options?: Record<string, string>) => string
): string => {
    if (remainingDays === 0) {
        return t('TRASH_EXPIRES_NEXT_CLEANUP');
    }
    if (remainingDays === 1) {
        return t('TRASH_EXPIRES_IN_ONE_DAY');
    }
    return t('TRASH_EXPIRES_IN_DAYS', { days: String(remainingDays) });
};

const TrashItemCard = ({
    item,
    isBusy,
    isSelected,
    onToggleSelection,
    onRestore,
    onDeleteForever,
}: TrashItemCardProps) => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const appLanguageTag = useAppLanguageTag();
    const itemName = trashItemName(item);
    const deletionMoment = formatDateTime(item.deleted_at, appLanguageTag);
    const remainingDays = daysUntilExpiry(item.expires_at, new Date());
    const ItemKindIcon = item.is_directory ? Folder : File;
    const itemKindLabel = t(item.is_directory ? 'TRASH_KIND_FOLDER' : 'TRASH_KIND_FILE');

    return (
        <article className={isSelected ? `${styles.item} ${styles.itemSelected}` : styles.item}>
            <div className={styles.itemIdentity}>
                <Checkbox
                    size="small"
                    checked={isSelected}
                    onChange={() => onToggleSelection(item)}
                    slotProps={{
                        input: { 'aria-label': t('TRASH_SELECT_ITEM', { name: itemName }) },
                    }}
                />
                <ItemKindIcon size={24} role="img" aria-label={itemKindLabel} />
                <div className={styles.itemInfo}>
                    <p className={styles.itemName}>{itemName}</p>
                    <p className={styles.itemOrigin}>
                        {t('TRASH_ORIGIN_LABEL')}: {trashItemOriginFolder(item)}
                    </p>
                    <div className={styles.itemMeta}>
                        {deletionMoment !== '' && (
                            <Chip
                                size="small"
                                variant="outlined"
                                label={`${t('TRASH_DELETED_AT_LABEL')}: ${deletionMoment}`}
                            />
                        )}
                        <Chip
                            size="small"
                            variant="outlined"
                            label={`${t('TRASH_SIZE_LABEL')}: ${formatSize(item.size ?? 0)}`}
                        />
                        {remainingDays !== undefined && (
                            <Chip
                                size="small"
                                variant="outlined"
                                color={remainingDays <= 1 ? 'warning' : 'default'}
                                label={expiryLabel(remainingDays, t)}
                            />
                        )}
                    </div>
                </div>
            </div>
            <div className={styles.itemActions}>
                <Button
                    variant="contained"
                    disabled={isBusy}
                    onClick={() => onRestore(item.id)}
                    startIcon={<ArchiveRestore size={16} />}
                >
                    {t('TRASH_RESTORE_BUTTON')}
                </Button>
                <Button
                    variant="outlined"
                    color="error"
                    disabled={isBusy}
                    onClick={() => onDeleteForever(item.id)}
                    startIcon={<Trash2 size={16} />}
                >
                    {t('TRASH_DELETE_FOREVER_BUTTON')}
                </Button>
            </div>
        </article>
    );
};

export default TrashItemCard;
