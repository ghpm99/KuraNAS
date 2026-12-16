import { Button } from '@mui/material';
import { Lock, ShieldCheck } from 'lucide-react';
import EmptyState from '@/components/emptyState/emptyState';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';
import useVaultLock from './useVaultLock';

const VaultUnlockedView = () => {
    const { t } = useI18n();
    const { lock, isLocking } = useVaultLock();

    return (
        <>
            <div className={styles.unlockedBar}>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Lock size={16} />}
                    disabled={isLocking}
                    onClick={() => lock()}
                >
                    {t('VAULT_LOCK_ACTION')}
                </Button>
            </div>
            <EmptyState
                icon={<ShieldCheck size={32} aria-hidden="true" />}
                title={t('VAULT_EMPTY_TITLE')}
                description={t('VAULT_EMPTY_DESCRIPTION')}
            />
        </>
    );
};

export default VaultUnlockedView;
