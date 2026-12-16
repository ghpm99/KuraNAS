import Checkbox from '@mui/material/Checkbox';
import FormControlLabel from '@mui/material/FormControlLabel';
import FormGroup from '@mui/material/FormGroup';
import FormLabel from '@mui/material/FormLabel';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import useI18n from '@/components/i18n/provider/i18nContext';
import { claudeCLIFunctionNames, type AIProviderDto, type ClaudeCLIFunctionName } from '@/types/aiProviders';
import ClaudeCLIStatusLine from './ClaudeCLIStatusLine';
import ClaudeCLITestButton from './ClaudeCLITestButton';
import SettingsFieldError from './SettingsFieldError';
import SettingsSaveStatus from './SettingsSaveStatus';
import useClaudeCLIProviderAutoSave, {
	isClaudeCLIFieldValueValid,
	type ClaudeCLIFormValues,
} from './useClaudeCLIProviderAutoSave';
import { inputTextFromNumber, numberFromInput } from './wholeNumberRange';
import styles from './AIProvidersSettingsSection.module.css';

type ClaudeCLIProviderSettingsCardProps = {
	provider: AIProviderDto;
};

const functionLabelKeys: Record<ClaudeCLIFunctionName, string> = {
	image_classification: 'AI_CLAUDE_CLI_FUNCTION_IMAGE_CLASSIFICATION',
	music_artist_clusters: 'AI_CLAUDE_CLI_FUNCTION_MUSIC_ARTIST_CLUSTERS',
	search_expansion: 'AI_CLAUDE_CLI_FUNCTION_SEARCH_EXPANSION',
	assistant_chat: 'AI_CLAUDE_CLI_FUNCTION_ASSISTANT_CHAT',
	assistant_agent: 'AI_CLAUDE_CLI_FUNCTION_ASSISTANT_AGENT',
	analytics_insights: 'AI_CLAUDE_CLI_FUNCTION_ANALYTICS_INSIGHTS',
};

const ClaudeCLIProviderSettingsCard = ({ provider }: ClaudeCLIProviderSettingsCardProps) => {
	const { t } = useI18n();
	const {
		values,
		saveStatus,
		sectionError,
		changeField,
		changeTextField,
		flushPendingValues,
		getFieldError,
	} = useClaudeCLIProviderAutoSave(provider);

	if (values === null) return null;

	const fieldErrorProps = (field: keyof ClaudeCLIFormValues & string, hintText?: string) => {
		const message = getFieldError(field);
		return { error: message !== undefined, helperText: message ?? hintText };
	};

	const numberFieldProps = (field: 'priority' | 'batch_size' | 'timeout_seconds') => ({
		type: 'number',
		value: inputTextFromNumber(values[field]),
		onChange: (event: React.ChangeEvent<HTMLInputElement>) =>
			changeTextField(field, numberFromInput(event.target.value)),
		onBlur: flushPendingValues,
		...fieldErrorProps(field),
		error:
			getFieldError(field) !== undefined ||
			(!Number.isNaN(values[field]) && !isClaudeCLIFieldValueValid(field, values[field])),
	});

	const toggleFunction = (functionName: ClaudeCLIFunctionName, isChecked: boolean) => {
		const remainingFunctions = values.allowed_functions.filter(
			(allowedFunction) => allowedFunction !== functionName
		);
		changeField(
			'allowed_functions',
			isChecked ? [...remainingFunctions, functionName] : remainingFunctions
		);
	};

	return (
		<div className={styles.provider}>
			<div className={styles.providerHeader}>
				<span className={styles.providerName}>
					<span>{t('AI_CLAUDE_CLI_TITLE')}</span>
				</span>
				<Switch
					checked={values.enabled}
					onChange={(_, isChecked) => changeField('enabled', isChecked)}
					slotProps={{ input: { 'aria-label': t('AI_CLAUDE_CLI_TITLE') } }}
				/>
			</div>
			<p className={styles.description}>{t('AI_CLAUDE_CLI_DESCRIPTION')}</p>

			<div className={styles.claudeFields}>
				<TextField
					size="small"
					label={t('AI_PROVIDERS_MODEL')}
					placeholder={t('AI_CLAUDE_CLI_MODEL_PLACEHOLDER')}
					value={values.model}
					onChange={(event) => changeTextField('model', event.target.value)}
					onBlur={flushPendingValues}
					slotProps={{ inputLabel: { shrink: true } }}
					{...fieldErrorProps('model')}
				/>
				<TextField
					size="small"
					label={t('AI_PROVIDERS_PRIORITY')}
					{...numberFieldProps('priority')}
				/>
				<TextField
					size="small"
					label={t('AI_CLAUDE_CLI_BINARY_PATH')}
					placeholder={t('AI_CLAUDE_CLI_BINARY_PATH_PLACEHOLDER')}
					value={values.binary_path}
					onChange={(event) => changeTextField('binary_path', event.target.value)}
					onBlur={flushPendingValues}
					slotProps={{ inputLabel: { shrink: true } }}
					{...fieldErrorProps('binary_path')}
				/>
				<TextField
					size="small"
					label={t('AI_CLAUDE_CLI_CONFIG_DIR')}
					value={values.config_dir}
					onChange={(event) => changeTextField('config_dir', event.target.value)}
					onBlur={flushPendingValues}
					{...fieldErrorProps('config_dir', t('AI_CLAUDE_CLI_CONFIG_DIR_HINT'))}
				/>
				<TextField
					size="small"
					label={t('AI_CLAUDE_CLI_BATCH_SIZE')}
					{...numberFieldProps('batch_size')}
				/>
				<TextField
					size="small"
					label={t('AI_CLAUDE_CLI_TIMEOUT')}
					{...numberFieldProps('timeout_seconds')}
				/>
			</div>

			<fieldset className={styles.functionsGroup}>
				<FormLabel component="legend">{t('AI_CLAUDE_CLI_FUNCTIONS_LEGEND')}</FormLabel>
				<FormGroup>
					{claudeCLIFunctionNames.map((functionName) => (
						<FormControlLabel
							key={functionName}
							label={t(functionLabelKeys[functionName])}
							control={
								<Checkbox
									size="small"
									checked={values.allowed_functions.includes(functionName)}
									onChange={(_, isChecked) => toggleFunction(functionName, isChecked)}
								/>
							}
						/>
					))}
				</FormGroup>
				<SettingsFieldError message={getFieldError('allowed_functions')} />
			</fieldset>

			<SettingsSaveStatus status={saveStatus} />
			<SettingsFieldError message={sectionError} />
			<ClaudeCLITestButton />
			<ClaudeCLIStatusLine />
		</div>
	);
};

export default ClaudeCLIProviderSettingsCard;
