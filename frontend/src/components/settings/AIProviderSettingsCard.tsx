import Chip from '@mui/material/Chip';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { AIProviderDto } from '@/types/aiProviders';
import SettingsFieldError from './SettingsFieldError';
import SettingsSaveStatus from './SettingsSaveStatus';
import useAIProviderAutoSave, { isAIProviderFieldValueValid } from './useAIProviderAutoSave';
import { inputTextFromNumber, numberFromInput } from './wholeNumberRange';
import styles from './AIProvidersSettingsSection.module.css';

type AIProviderSettingsCardProps = {
	provider: AIProviderDto;
};

const AIProviderSettingsCard = ({ provider }: AIProviderSettingsCardProps) => {
	const { t } = useI18n();
	const {
		values,
		saveStatus,
		sectionError,
		changeField,
		changeTextField,
		flushPendingValues,
		getFieldError,
	} = useAIProviderAutoSave(provider);

	if (values === null) return null;

	const isApiKeyMissing = provider.requires_api_key && !provider.api_key_configured;
	const hasBaseUrl = provider.name !== 'anthropic';
	const hasKeepAlive = provider.name === 'ollama';
	const fieldErrorProps = (
		field: keyof typeof values & string,
		isValid = true,
		hintText?: string
	) => {
		const message = getFieldError(field);
		return {
			error: !isValid || message !== undefined,
			helperText: message ?? hintText,
		};
	};
	const isTimeoutUnsetOrValid =
		Number.isNaN(values.timeout_seconds) ||
		isAIProviderFieldValueValid('timeout_seconds', values.timeout_seconds);

	return (
		<div className={styles.provider}>
			<div className={styles.providerHeader}>
				<span className={styles.providerName}>
					<span className={styles.providerLabel}>{provider.name}</span>
					{isApiKeyMissing ? (
						<Chip size="small" color="warning" label={t('AI_PROVIDERS_NO_API_KEY')} />
					) : null}
					{values.enabled ? (
						<Chip size="small" color="success" label={t('AI_PROVIDERS_ACTIVE')} variant="outlined" />
					) : null}
				</span>
				<Switch
					checked={values.enabled}
					onChange={(_, isChecked) => changeField('enabled', isChecked)}
					disabled={isApiKeyMissing}
				/>
			</div>

			<div className={styles.fields}>
				<TextField
					size="small"
					label={t('AI_PROVIDERS_MODEL')}
					value={values.model}
					onChange={(event) => changeTextField('model', event.target.value)}
					onBlur={flushPendingValues}
					{...fieldErrorProps('model')}
				/>
				{hasBaseUrl ? (
					<TextField
						size="small"
						label={t('AI_PROVIDERS_BASE_URL')}
						value={values.base_url}
						onChange={(event) => changeTextField('base_url', event.target.value)}
						onBlur={flushPendingValues}
						{...fieldErrorProps('base_url')}
					/>
				) : (
					<span />
				)}
				<TextField
					size="small"
					type="number"
					label={t('AI_PROVIDERS_PRIORITY')}
					value={inputTextFromNumber(values.priority)}
					onChange={(event) =>
						changeTextField('priority', numberFromInput(event.target.value))
					}
					onBlur={flushPendingValues}
					{...fieldErrorProps(
						'priority',
						isAIProviderFieldValueValid('priority', values.priority)
					)}
				/>
				<SettingsSaveStatus status={saveStatus} />
			</div>

			<div className={styles.fields}>
				<TextField
					size="small"
					type="number"
					label={t('AI_PROVIDERS_TIMEOUT')}
					value={inputTextFromNumber(values.timeout_seconds)}
					onChange={(event) =>
						changeTextField('timeout_seconds', numberFromInput(event.target.value))
					}
					onBlur={flushPendingValues}
					{...fieldErrorProps(
						'timeout_seconds',
						isTimeoutUnsetOrValid,
						provider.name === 'ollama' ? t('AI_PROVIDERS_TIMEOUT_HINT') : undefined
					)}
				/>
				{hasKeepAlive ? (
					<TextField
						size="small"
						label={t('AI_PROVIDERS_KEEP_ALIVE')}
						value={values.keep_alive}
						onChange={(event) => changeTextField('keep_alive', event.target.value)}
						onBlur={flushPendingValues}
						{...fieldErrorProps('keep_alive')}
					/>
				) : (
					<span />
				)}
				<span />
				<span />
			</div>
			<SettingsFieldError message={sectionError} />
		</div>
	);
};

export default AIProviderSettingsCard;
