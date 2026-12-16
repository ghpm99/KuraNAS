import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import LinearProgress from '@mui/material/LinearProgress';
import TextField from '@mui/material/TextField';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDecimalNumber } from '@/shared/utils/formatDecimalNumber';
import JobDetailLink from '@/components/jobs/JobDetailLink';
import AIProviderSettingsCard from './AIProviderSettingsCard';
import ClaudeCLIProviderSettingsCard from './ClaudeCLIProviderSettingsCard';
import useAIProvidersSettings from './useAIProvidersSettings';
import styles from './AIProvidersSettingsSection.module.css';

type AIProvidersSettingsSectionProps = {
	className?: string;
};

const formatModelSize = (bytes: number, languageTag: string): string => {
	if (!bytes) return '-';
	const units = ['B', 'KB', 'MB', 'GB', 'TB'];
	let value = bytes;
	let unit = 0;
	while (value >= 1024 && unit < units.length - 1) {
		value /= 1024;
		unit += 1;
	}
	return `${formatDecimalNumber(value, languageTag, value < 10 && unit > 0 ? 1 : 0)} ${units[unit]}`;
};

const AIProvidersSettingsSection = ({ className = '' }: AIProvidersSettingsSectionProps) => {
	const languageTag = useAppLanguageTag();
	const {
		t,
		providers,
		isLoading,
		hasError,
		ollamaStatus,
		ollamaLoading,
		pullModelName,
		setPullModelName,
		handlePull,
		isPulling,
		pullProgress,
		lastPullJobId,
		handleDeleteModel,
		isDeleting,
	} = useAIProvidersSettings();

	const sectionClassName = `${className} ${styles.section}`.trim();

	if (isLoading) {
		return (
			<section className={sectionClassName}>
				<div className={styles.header}>
					<h2 className={styles.title}>{t('AI_PROVIDERS_TITLE')}</h2>
					<p className={styles.description}>{t('AI_PROVIDERS_DESCRIPTION')}</p>
				</div>
				<CircularProgress size={20} />
			</section>
		);
	}

	const ollamaEnabled = providers.some(
		(provider) => provider.name === 'ollama' && provider.enabled
	);

	return (
		<section className={sectionClassName}>
			<div className={styles.header}>
				<h2 className={styles.title}>{t('AI_PROVIDERS_TITLE')}</h2>
				<p className={styles.description}>{t('AI_PROVIDERS_DESCRIPTION')}</p>
			</div>

			{hasError ? <Alert severity="error">{t('AI_PROVIDERS_LOAD_ERROR')}</Alert> : null}
			<Alert severity="info">{t('AI_PROVIDERS_FALLBACK_HINT')}</Alert>

			{providers.map((provider) =>
				provider.name === 'claude_cli' ? (
					<ClaudeCLIProviderSettingsCard key={provider.name} provider={provider} />
				) : (
					<AIProviderSettingsCard key={provider.name} provider={provider} />
				)
			)}

			{ollamaEnabled ? (
				<div className={styles.ollamaPanel}>
					<div className={styles.providerHeader}>
						<span className={styles.providerName}>{t('AI_OLLAMA_MODELS_TITLE')}</span>
						{ollamaLoading ? (
							<CircularProgress size={16} />
						) : (
							<Chip
								size="small"
								color={ollamaStatus?.reachable ? 'success' : 'error'}
								label={
									ollamaStatus?.reachable
										? `${t('AI_OLLAMA_REACHABLE')} ${ollamaStatus?.version ?? ''}`.trim()
										: t('AI_OLLAMA_UNREACHABLE')
								}
							/>
						)}
					</div>

					<div className={styles.pullRow}>
						<TextField
							size="small"
							label={t('AI_OLLAMA_PULL_PLACEHOLDER')}
							value={pullModelName}
							onChange={(event) => setPullModelName(event.target.value)}
							disabled={isPulling || !ollamaStatus?.reachable}
						/>
						<Button
							variant="contained"
							onClick={() => void handlePull()}
							disabled={
								isPulling ||
								!ollamaStatus?.reachable ||
								pullModelName.trim().length === 0
							}
						>
							{isPulling ? t('AI_OLLAMA_PULLING') : t('AI_OLLAMA_PULL')}
						</Button>
					</div>

					{isPulling ? (
						<LinearProgress variant="determinate" value={pullProgress} />
					) : null}

					<JobDetailLink jobId={lastPullJobId} />

					{(ollamaStatus?.models ?? []).map((model) => (
						<div key={model.name} className={styles.modelRow}>
							<div className={styles.modelMeta}>
								<span className={styles.modelName}>{model.name}</span>
								<span className={styles.modelDetail}>
									{formatModelSize(model.size, languageTag)}
									{model.parameter_size ? ` · ${model.parameter_size}` : ''}
									{model.quantization_level
										? ` · ${model.quantization_level}`
										: ''}
								</span>
							</div>
							<Button
								color="error"
								size="small"
								onClick={() => void handleDeleteModel(model.name)}
								disabled={isDeleting}
							>
								{t('AI_OLLAMA_DELETE_MODEL')}
							</Button>
						</div>
					))}

					{ollamaStatus?.reachable && (ollamaStatus?.models ?? []).length === 0 ? (
						<p className={styles.modelDetail}>{t('AI_OLLAMA_NO_MODELS')}</p>
					) : null}
				</div>
			) : null}
		</section>
	);
};

export default AIProvidersSettingsSection;
