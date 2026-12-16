import Button from '@mui/material/Button';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { testClaudeCLIProvider } from '@/service/aiProviders';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { ClaudeCLITestResult } from '@/types/aiProviders';
import { claudeCLIStatusQueryKey } from './claudeCLIStatusQueryKey';
import styles from './AIProvidersSettingsSection.module.css';

const ClaudeCLITestButton = () => {
	const { t } = useI18n();
	const queryClient = useQueryClient();
	const testMutation = useMutation({
		mutationFn: testClaudeCLIProvider,
		onSettled: () => queryClient.invalidateQueries({ queryKey: claudeCLIStatusQueryKey }),
	});

	const outcomeText = (): string | undefined => {
		if (testMutation.isError) {
			return extractBackendErrorMessage(testMutation.error) ?? t('AI_CLAUDE_CLI_TEST_FAILED');
		}
		const testResult: ClaudeCLITestResult | undefined = testMutation.data;
		if (!testResult) return undefined;
		if (testResult.ok) {
			return t('AI_CLAUDE_CLI_TEST_OK', {
				version: testResult.version ?? '',
				model: testResult.model ?? '',
			});
		}
		return testResult.message || t('AI_CLAUDE_CLI_TEST_FAILED');
	};

	return (
		<div className={styles.testRow}>
			<Button
				variant="outlined"
				size="small"
				onClick={() => testMutation.mutate()}
				disabled={testMutation.isPending}
			>
				{testMutation.isPending ? t('AI_CLAUDE_CLI_TESTING') : t('AI_CLAUDE_CLI_TEST')}
			</Button>
			<span role="status">{outcomeText()}</span>
		</div>
	);
};

export default ClaudeCLITestButton;
