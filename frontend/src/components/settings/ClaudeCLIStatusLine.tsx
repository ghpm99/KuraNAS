import CircularProgress from '@mui/material/CircularProgress';
import { useQuery } from '@tanstack/react-query';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getClaudeCLIStatus } from '@/service/aiProviders';
import type { ClaudeCLIStatus } from '@/types/aiProviders';
import { claudeCLIStatusQueryKey } from './claudeCLIStatusQueryKey';
import styles from './AIProvidersSettingsSection.module.css';

const ClaudeCLIStatusLine = () => {
	const { t } = useI18n();
	const languageTag = useAppLanguageTag();
	const { data: status, isLoading, isError } = useQuery({
		queryKey: claudeCLIStatusQueryKey,
		queryFn: getClaudeCLIStatus,
		retry: false,
	});

	if (isLoading) {
		return (
			<span className={styles.statusLine}>
				<CircularProgress size={14} aria-label={t('AI_CLAUDE_CLI_STATUS_LOADING')} />
			</span>
		);
	}
	if (isError || !status) {
		return <span className={styles.statusLine}>{t('AI_CLAUDE_CLI_STATUS_ERROR')}</span>;
	}

	const formatTime = (isoTimestamp: string) =>
		new Intl.DateTimeFormat(languageTag, { hour: '2-digit', minute: '2-digit' }).format(
			new Date(isoTimestamp)
		);
	const formatDateTime = (isoTimestamp: string) =>
		new Intl.DateTimeFormat(languageTag, { dateStyle: 'short', timeStyle: 'short' }).format(
			new Date(isoTimestamp)
		);

	const situationText = situationOf(status, t, formatTime);
	const lastTest = status.last_test;

	return (
		<span className={styles.statusLine}>
			<span>{situationText}</span>
			{lastTest ? (
				<span>
					{t(lastTest.ok ? 'AI_CLAUDE_CLI_LAST_TEST_OK' : 'AI_CLAUDE_CLI_LAST_TEST_FAILED', {
						time: formatDateTime(lastTest.tested_at),
					})}
				</span>
			) : null}
		</span>
	);
};

const situationOf = (
	status: ClaudeCLIStatus,
	t: (key: string, variables?: Record<string, string>) => string,
	formatTime: (isoTimestamp: string) => string
): string => {
	if (!status.enabled) return t('AI_CLAUDE_CLI_STATUS_DISABLED');
	if (status.available) return t('AI_CLAUDE_CLI_STATUS_AVAILABLE');
	if (status.unavailable_until) {
		return t('AI_CLAUDE_CLI_STATUS_UNAVAILABLE_UNTIL', {
			time: formatTime(status.unavailable_until),
		});
	}
	return t('AI_CLAUDE_CLI_STATUS_UNAVAILABLE');
};

export default ClaudeCLIStatusLine;
