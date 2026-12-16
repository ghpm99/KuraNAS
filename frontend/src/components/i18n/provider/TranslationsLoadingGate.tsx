import { CircularProgress } from '@mui/material';
import { fallbackCatalog } from './fallbackCatalog';
import styles from './TranslationsLoadingGate.module.css';

const TranslationsLoadingGate = () => (
    <div className={styles.gate} role="status" aria-busy="true">
        <CircularProgress aria-label={fallbackCatalog.LOADING} />
    </div>
);

export default TranslationsLoadingGate;
