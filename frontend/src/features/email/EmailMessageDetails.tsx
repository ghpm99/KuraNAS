import { CircularProgress } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import ErrorState from '@/components/errorState/errorState';
import type { EmailMessageSummaryDto } from '@/types/email';
import useEmailMessageSummary from './useEmailMessageSummary';
import styles from './EmailScreen.module.css';

type EmailMessageDetailsProps = {
	messageId: number;
	id?: string;
};

const flaggedVerdicts = ['suspicious', 'malicious'];

const EmailMessageDetails = ({ messageId, id }: EmailMessageDetailsProps) => {
	const { t } = useI18n();
	const { summary, isLoading, isError, isNotAnalyzedYet, errorMessage, retry } =
		useEmailMessageSummary(messageId);

	const translateRule = (ruleName: string) => {
		const ruleKey = `EMAIL_PREFILTER_RULE_${ruleName.toUpperCase()}`;
		const translatedRule = t(ruleKey);
		return translatedRule === ruleKey ? ruleName : translatedRule;
	};

	const renderLoaded = (loadedSummary: EmailMessageSummaryDto) => {
		const evidence = loadedSummary.evidence ?? [];
		const prefilterRules = loadedSummary.prefilter_rules ?? [];
		const isLegitimate = loadedSummary.verdict === 'legitimate';
		const isFlagged = flaggedVerdicts.includes(loadedSummary.verdict);
		const hasEvidence = evidence.length > 0;
		const providerLabel = [loadedSummary.provider_used, loadedSummary.model_used]
			.filter(Boolean)
			.join(' / ');

		return (
			<>
				{isLegitimate && loadedSummary.summary ? (
					<p className={styles.summary}>{loadedSummary.summary}</p>
				) : null}
				{isFlagged || hasEvidence ? (
					<section className={styles.detailsSection}>
						<h4 className={styles.detailsTitle}>{t('EMAIL_DETAILS_WHY_FLAGGED')}</h4>
						{hasEvidence ? (
							<ul className={styles.detailsList}>
								{evidence.map((evidenceLine, evidenceIndex) => (
									<li key={`${evidenceIndex}-${evidenceLine}`}>{evidenceLine}</li>
								))}
							</ul>
						) : (
							<p className={styles.detailsMuted}>{t('EMAIL_DETAILS_NO_EVIDENCE')}</p>
						)}
					</section>
				) : null}
				{prefilterRules.length > 0 ? (
					<section className={styles.detailsSection}>
						<h4 className={styles.detailsTitle}>
							{t('EMAIL_DETAILS_PREFILTER_RULES')}
						</h4>
						<ul className={styles.detailsList}>
							{prefilterRules.map((ruleName) => (
								<li key={ruleName}>{translateRule(ruleName)}</li>
							))}
						</ul>
					</section>
				) : null}
				{loadedSummary.verdict ? (
					<p className={styles.detailsMuted}>
						{t('EMAIL_DETAILS_RISK_SCORE', { score: String(loadedSummary.risk_score) })}
					</p>
				) : null}
				{providerLabel ? (
					<p className={styles.detailsMuted}>
						{t('EMAIL_DETAILS_PROVIDER', { provider: providerLabel })}
					</p>
				) : null}
			</>
		);
	};

	const renderBody = () => {
		if (isLoading) {
			return (
				<div className={styles.state}>
					<CircularProgress size={16} />
					<span>{t('EMAIL_DETAILS_LOADING')}</span>
				</div>
			);
		}
		if (isNotAnalyzedYet) {
			return (
				<p className={styles.detailsMuted}>
					{errorMessage ?? t('EMAIL_DETAILS_NOT_ANALYZED')}
				</p>
			);
		}
		if (isError || !summary) {
			return (
				<ErrorState
					title={t('EMAIL_DETAILS_LOAD_ERROR')}
					backendMessage={errorMessage}
					onRetry={retry}
				/>
			);
		}
		return renderLoaded(summary);
	};

	return (
		<div className={styles.details} id={id}>
			{renderBody()}
		</div>
	);
};

export default EmailMessageDetails;
