import useI18n from '@/components/i18n/provider/i18nContext';
import { findNoticeableIndexStateLabelKey } from './documentIndexStateLabelKey';
import styles from './DocumentIndexStateBadge.module.css';

type DocumentIndexStateBadgeProps = {
    indexState?: string;
};

const DocumentIndexStateBadge = ({ indexState }: DocumentIndexStateBadgeProps) => {
    const { t } = useI18n();
    const labelKey = findNoticeableIndexStateLabelKey(indexState);
    if (!labelKey) return null;

    const badgeClassName =
        indexState === 'failed' ? `${styles.badge} ${styles.failed}` : styles.badge;
    return <span className={badgeClassName}>{t(labelKey)}</span>;
};

export default DocumentIndexStateBadge;
