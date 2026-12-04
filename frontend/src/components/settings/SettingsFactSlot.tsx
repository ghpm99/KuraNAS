import Button from '@mui/material/Button';
import CircularProgress from '@mui/material/CircularProgress';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import styles from './SettingsFactSlot.module.css';

type SettingsFactSlotProps<TFact> = {
	query: UseQueryResult<TFact>;
	isValid: (fact: TFact | undefined) => fact is TFact;
	fallbackErrorKey: string;
	isRetryable?: boolean;
	children: (fact: TFact) => ReactNode;
};

const SettingsFactSlot = <TFact,>({
	query,
	isValid,
	fallbackErrorKey,
	isRetryable = false,
	children,
}: SettingsFactSlotProps<TFact>) => {
	const { t } = useI18n();
	if (query.isLoading) {
		return <CircularProgress size={12} aria-label={t('LOADING')} />;
	}
	if (query.isError || !isValid(query.data)) {
		const errorMessage = extractBackendErrorMessage(query.error) ?? t(fallbackErrorKey);
		if (!isRetryable) {
			return <span className={styles.factError}>{errorMessage}</span>;
		}
		return (
			<span className={`${styles.factError} ${styles.factErrorWithRetry}`}>
				{errorMessage}
				<Button size="small" variant="text" onClick={() => void query.refetch()}>
					{t('TRY_AGAIN')}
				</Button>
			</span>
		);
	}
	return <>{children(query.data)}</>;
};

export default SettingsFactSlot;
