import { Chip } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { formatDate, getFileTypeInfo } from '@/utils';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import styles from './HomeScreen.module.css';

export type HomeFileListItem = {
    id: number;
    name: string;
    path: string;
    parent_path: string;
    format: string;
    size_bytes?: number;
    size?: number;
    created_at: string;
    updated_at?: string;
};

interface HomeFileListCardProps {
    file: HomeFileListItem;
    onClick: () => void;
}

const HomeFileListCard = ({ file, onClick }: HomeFileListCardProps) => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const fileType = getFileTypeInfo(file.format);

    return (
        <button type="button" className={styles.recentCardButton} onClick={onClick}>
            <div className={styles.recentCard}>
                <div className={styles.recentIcon}>
                    <span className={styles.recentIconLabel}>{t(fileType.description)}</span>
                </div>
                <div className={styles.recentContent}>
                    <div className={styles.recentHeader}>
                        <h3 className={styles.recentTitle}>{file.name}</h3>
                        <Chip
                            size="small"
                            label={file.format || file.name.split('.').pop() || '--'}
                        />
                    </div>
                    <p className={styles.recentMeta}>
                        {formatSize(file.size_bytes ?? file.size ?? 0)} ·{' '}
                        {formatDate(file.updated_at || file.created_at)}
                    </p>
                    <p className={styles.recentPath}>{file.parent_path}</p>
                </div>
            </div>
        </button>
    );
};

export default HomeFileListCard;
