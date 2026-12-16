import { Button } from '@mui/material';
import { Lock, Plus, RefreshCw, Settings } from 'lucide-react';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { VaultItemDto } from '@/types/vault';
import styles from './VaultScreen.module.css';
import VaultIdleIndicator from './VaultIdleIndicator';
import VaultItemDetailDialog from './VaultItemDetailDialog';
import VaultItemFormDialog from './VaultItemFormDialog';
import VaultItemList from './VaultItemList';
import VaultSearchField from './VaultSearchField';
import VaultSettingsPanel from './VaultSettingsPanel';
import type { VaultItemEditor } from './useVaultItemEditor';
import useVaultItems from './useVaultItems';
import useVaultLock from './useVaultLock';
import useVaultSearch from './useVaultSearch';

type VaultUnlockedViewProps = {
    editor: VaultItemEditor;
};

const VaultUnlockedView = ({ editor }: VaultUnlockedViewProps) => {
    const { t } = useI18n();
    const { lock, isLocking } = useVaultLock();
    const { typedText, searchText, hasSearch, changeSearch, clearSearch } = useVaultSearch();
    const itemsState = useVaultItems(searchText);
    const [isSettingsOpen, setIsSettingsOpen] = useState(false);
    const [openedItem, setOpenedItem] = useState<VaultItemDto | undefined>(undefined);
    const { editorState, startCreating, startEditing, changeDraft, closeEditor } = editor;

    const editOpenedItem = (item: VaultItemDto) => {
        setOpenedItem(undefined);
        startEditing(item);
    };

    const showSavedItem = (savedItem: VaultItemDto) => {
        if (editorState?.editedItemId !== undefined) setOpenedItem(savedItem);
        closeEditor();
    };

    return (
        <>
            <div className={styles.unlockedBar}>
                <div className={styles.searchSlot}>
                    <VaultSearchField value={typedText} onChange={changeSearch} />
                </div>
                <Button
                    size="small"
                    variant="contained"
                    startIcon={<Plus size={16} />}
                    onClick={startCreating}
                >
                    {t('VAULT_NEW_ITEM')}
                </Button>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<RefreshCw size={16} />}
                    onClick={itemsState.reload}
                >
                    {t('VAULT_RELOAD')}
                </Button>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Settings size={16} />}
                    aria-expanded={isSettingsOpen}
                    onClick={() => setIsSettingsOpen((isOpen) => !isOpen)}
                >
                    {t('VAULT_SETTINGS_ACTION')}
                </Button>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Lock size={16} />}
                    disabled={isLocking}
                    onClick={() => lock()}
                >
                    {t('VAULT_LOCK_ACTION')}
                </Button>
                <VaultIdleIndicator />
            </div>
            {isSettingsOpen ? <VaultSettingsPanel /> : null}
            <VaultItemList
                itemsState={itemsState}
                hasSearch={hasSearch}
                onClearSearch={clearSearch}
                onOpenItem={setOpenedItem}
            />
            {openedItem ? (
                <VaultItemDetailDialog
                    key={openedItem.id}
                    item={openedItem}
                    onClose={() => setOpenedItem(undefined)}
                    onEdit={editOpenedItem}
                />
            ) : null}
            {editorState ? (
                <VaultItemFormDialog
                    editorState={editorState}
                    onChangeDraft={changeDraft}
                    onSaved={showSavedItem}
                    onClose={closeEditor}
                />
            ) : null}
        </>
    );
};

export default VaultUnlockedView;
