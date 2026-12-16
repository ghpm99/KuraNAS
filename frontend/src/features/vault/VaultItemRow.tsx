import { Globe } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import type { VaultItemDto } from '@/types/vault';
import styles from './VaultItemList.module.css';
import { extractUrlHost } from './extractUrlHost';

type VaultItemRowProps = {
    item: VaultItemDto;
    onOpen: (item: VaultItemDto) => void;
};

const VaultItemRow = ({ item, onOpen }: VaultItemRowProps) => {
    const { t } = useI18n();
    const formatRelativeDate = useFormatRelativeDate();
    const urlHost = extractUrlHost(item.url);

    return (
        <li>
            <button type="button" className={styles.row} onClick={() => onOpen(item)}>
                <span className={styles.title}>{item.title || t('VAULT_UNTITLED')}</span>
                <span className={styles.secondary}>{item.username}</span>
                {urlHost ? (
                    <span className={styles.host}>
                        <Globe size={14} aria-hidden="true" />
                        {urlHost}
                    </span>
                ) : null}
                <span className={styles.updatedAt}>{formatRelativeDate(item.updated_at)}</span>
            </button>
        </li>
    );
};

export default VaultItemRow;
