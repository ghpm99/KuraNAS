import { Button, CircularProgress } from '@mui/material';
import { ShieldCheck } from 'lucide-react';
import EmptyState from '@/components/emptyState/emptyState';
import useI18n from '@/components/i18n/provider/i18nContext';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import type { VaultItemDto } from '@/types/vault';
import styles from './VaultItemList.module.css';
import VaultItemRow from './VaultItemRow';
import type useVaultItems from './useVaultItems';

type VaultItemListProps = {
    itemsState: ReturnType<typeof useVaultItems>;
    hasSearch: boolean;
    onClearSearch: () => void;
    onOpenItem: (item: VaultItemDto) => void;
};

const VaultItemList = ({
    itemsState,
    hasSearch,
    onClearSearch,
    onOpenItem,
}: VaultItemListProps) => {
    const { t } = useI18n();
    const {
        items,
        isLoading,
        isError,
        isNextPageError,
        hasNextPage,
        isFetchingNextPage,
        errorMessage,
        fetchNextPage,
        retryFailedPage,
    } = itemsState;

    if (isLoading) {
        return <CircularProgress size={20} aria-label={t('VAULT_ITEMS_LOADING')} />;
    }

    const emptyState = hasSearch ? (
        <EmptyState
            icon={<ShieldCheck size={32} aria-hidden="true" />}
            title={t('VAULT_SEARCH_EMPTY_TITLE')}
            description={t('VAULT_SEARCH_EMPTY_DESCRIPTION')}
            actions={
                <Button size="small" variant="outlined" onClick={onClearSearch}>
                    {t('VAULT_SEARCH_CLEAR')}
                </Button>
            }
        />
    ) : (
        <EmptyState
            icon={<ShieldCheck size={32} aria-hidden="true" />}
            title={t('VAULT_EMPTY_TITLE')}
            description={t('VAULT_EMPTY_DESCRIPTION')}
        />
    );
    const isListFullyLoaded = items.length > 0 && !hasNextPage && !isNextPageError;

    return (
        <ListFeedback
            isEmpty={items.length === 0}
            isError={isError}
            isNextPageError={isNextPageError}
            errorTitle={t('VAULT_ITEMS_LOAD_ERROR')}
            errorMessage={errorMessage}
            onRetry={retryFailedPage}
            hasNextPage={hasNextPage}
            isFetchingNextPage={isFetchingNextPage}
            onLoadMore={fetchNextPage}
            emptyState={emptyState}
        >
            <ul className={styles.list} aria-label={t('NAV_VAULT')}>
                {items.map((item) => (
                    <VaultItemRow key={item.id} item={item} onOpen={onOpenItem} />
                ))}
            </ul>
            {isListFullyLoaded ? (
                <p className={styles.total}>
                    {t('VAULT_ITEMS_TOTAL', { count: String(items.length) })}
                </p>
            ) : null}
        </ListFeedback>
    );
};

export default VaultItemList;
