import { useState } from 'react';
import type { VaultItemDto } from '@/types/vault';
import { buildDraftFromItem, emptyVaultItemDraft, type VaultItemDraft } from './vaultItemDraft';

export type VaultItemEditorState = {
    editedItemId: number | undefined;
    draft: VaultItemDraft;
};

/**
 * Estado em memória do formulário de item. Vive acima do conteúdo aberto do cofre para que
 * trancar a sessão não descarte o que estava sendo digitado.
 */
const useVaultItemEditor = () => {
    const [editorState, setEditorState] = useState<VaultItemEditorState | undefined>(undefined);

    return {
        editorState,
        startCreating: () =>
            setEditorState({ editedItemId: undefined, draft: emptyVaultItemDraft }),
        startEditing: (item: VaultItemDto) =>
            setEditorState({ editedItemId: item.id, draft: buildDraftFromItem(item) }),
        changeDraft: (draftChanges: Partial<VaultItemDraft>) =>
            setEditorState((currentState) =>
                currentState
                    ? { ...currentState, draft: { ...currentState.draft, ...draftChanges } }
                    : currentState
            ),
        closeEditor: () => setEditorState(undefined),
    };
};

export type VaultItemEditor = ReturnType<typeof useVaultItemEditor>;

export default useVaultItemEditor;
