import { Link } from 'react-router-dom';
import { Alert, Button, Chip, CircularProgress } from '@mui/material';
import styles from './ExternalDependenciesPanel.module.css';
import { useExternalDependenciesPanel } from './useExternalDependenciesPanel';

const ExternalDependenciesPanel = () => {
    const { t, dependencyRows, isLoadingDependencies, hasLoadFailed, loadErrorMessage, retryLoad } =
        useExternalDependenciesPanel();

    if (isLoadingDependencies) {
        return (
            <div className={styles.loading}>
                <CircularProgress size={24} />
            </div>
        );
    }

    if (hasLoadFailed) {
        return (
            <Alert
                severity="error"
                action={
                    <Button color="inherit" size="small" onClick={retryLoad}>
                        {t('TRY_AGAIN')}
                    </Button>
                }
            >
                {loadErrorMessage}
            </Alert>
        );
    }

    if (dependencyRows.length === 0) {
        return <p className={styles.empty}>{t('DEPENDENCY_LIST_EMPTY')}</p>;
    }

    return (
        <ul className={styles.list}>
            {dependencyRows.map((row) => (
                <li key={row.name} className={styles.card}>
                    <div className={styles.cardHeader}>
                        <h3 className={styles.name}>{row.displayName}</h3>
                        <Chip
                            size="small"
                            variant="outlined"
                            color={row.isInstalled ? 'success' : 'warning'}
                            label={
                                row.isInstalled
                                    ? t('DEPENDENCY_INSTALLED')
                                    : t('DEPENDENCY_NOT_INSTALLED')
                            }
                        />
                        {row.versionLabel && (
                            <span className={styles.version}>{row.versionLabel}</span>
                        )}
                    </div>
                    <p className={styles.enables}>{row.enables}</p>
                    {!row.isInstalled && (
                        <div className={styles.unavailable}>
                            <span className={styles.unavailableLabel}>
                                {t('DEPENDENCY_UNAVAILABLE_WITHOUT_LABEL')}
                            </span>{' '}
                            <span>{row.unavailableWithout}</span>
                        </div>
                    )}
                    {!row.isInstalled && row.configureHref && (
                        <Button
                            component={Link}
                            to={row.configureHref}
                            size="small"
                            variant="outlined"
                        >
                            {row.configureLabel}
                        </Button>
                    )}
                </li>
            ))}
        </ul>
    );
};

export default ExternalDependenciesPanel;
