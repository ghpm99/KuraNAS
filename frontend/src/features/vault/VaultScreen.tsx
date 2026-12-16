import { CircularProgress } from '@mui/material';
import { useState } from 'react';
import ErrorState from '@/components/errorState/errorState';
import useI18n from '@/components/i18n/provider/i18nContext';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import VaultLockedPanel from './VaultLockedPanel';
import VaultNotConfigured from './VaultNotConfigured';
import VaultSessionProvider from './VaultSessionProvider';
import VaultSetupFlow from './VaultSetupFlow';
import VaultUnavailable from './VaultUnavailable';
import VaultUnlockedView from './VaultUnlockedView';
import useVaultItemEditor from './useVaultItemEditor';
import { useVaultSession } from './vaultSessionContext';
import useVaultStatus from './useVaultStatus';

const VaultScreenContent = () => {
    const { t } = useI18n();
    const { sessionToken } = useVaultSession();
    const { status, isLoading, isUnavailable, isError, errorMessage, retry } = useVaultStatus();
    const [isSettingUp, setIsSettingUp] = useState(false);
    const itemEditor = useVaultItemEditor();

    const renderBody = () => {
        if (isLoading) return <CircularProgress size={20} aria-label={t('VAULT_LOADING')} />;
        if (isUnavailable) return <VaultUnavailable serverMessage={errorMessage} onRetry={retry} />;
        if (isError || !status) {
            return (
                <ErrorState
                    title={t('VAULT_LOAD_ERROR')}
                    backendMessage={errorMessage}
                    onRetry={retry}
                />
            );
        }
        if (isSettingUp) return <VaultSetupFlow onFinished={() => setIsSettingUp(false)} />;
        if (!status.configured) {
            return <VaultNotConfigured onStartSetup={() => setIsSettingUp(true)} />;
        }
        if (!sessionToken) return <VaultLockedPanel lockedUntil={status.locked_until} />;
        return <VaultUnlockedView editor={itemEditor} />;
    };

    return (
        <PageContainer>
            <PageHeader title={t('NAV_VAULT')} subtitle={t('VAULT_PAGE_DESCRIPTION')} />
            {renderBody()}
        </PageContainer>
    );
};

const VaultScreen = () => (
    <VaultSessionProvider>
        <VaultScreenContent />
    </VaultSessionProvider>
);

export default VaultScreen;
