import { Link } from 'react-router-dom';
import { buildFilesUrl } from '@/app/routes';
import { savedStatuses } from './uploadBatchProgress';
import type { UploadItem } from './uploadQueueTypes';
import styles from './uploadQueuePanel.module.css';

const UploadItemName = ({ item }: { item: UploadItem }) => {
    const isSavedStatus = savedStatuses.includes(item.status);

    if (!isSavedStatus || !item.savedPath) {
        return (
            <span className={styles.fileName} title={item.displayName}>
                {item.displayName}
            </span>
        );
    }

    return (
        <Link
            className={`${styles.fileName} ${styles.fileLink}`}
            title={item.displayName}
            to={buildFilesUrl(item.savedPath)}
        >
            {item.displayName}
        </Link>
    );
};

export default UploadItemName;
