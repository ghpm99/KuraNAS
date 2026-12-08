import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Link from '@mui/material/Link';
import MenuItem from '@mui/material/MenuItem';
import { useState } from 'react';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import type {
	EmailAccountDto,
	EmailAccountStatus,
	EmailProvider,
	EmailAiProvider,
	EmailDeviceCodeStatus,
} from '@/types/email';
import EmailLinkGuide from './EmailLinkGuide';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import useEmailSettings, { isCloudEmailProvider } from './useEmailSettings';
import styles from './EmailSettingsSection.module.css';

type EmailSettingsSectionProps = {
	className?: string;
};

const statusKeyByAccountStatus: Record<EmailAccountStatus, string> = {
	linked: 'SETTINGS_EMAIL_STATUS_LINKED',
	error: 'SETTINGS_EMAIL_STATUS_ERROR',
	reauth_required: 'SETTINGS_EMAIL_STATUS_REAUTH_REQUIRED',
};

const providerKeyByEmailProvider: Record<EmailProvider, string> = {
	google: 'SETTINGS_EMAIL_PROVIDER_GOOGLE',
	microsoft: 'SETTINGS_EMAIL_PROVIDER_MICROSOFT',
};

const deviceStatusKeyByStatus: Record<EmailDeviceCodeStatus, string> = {
	idle: 'SETTINGS_EMAIL_DEVICE_PENDING',
	pending: 'SETTINGS_EMAIL_DEVICE_PENDING',
	linked: 'SETTINGS_EMAIL_DEVICE_LINKED',
	expired: 'SETTINGS_EMAIL_DEVICE_EXPIRED',
	error: 'SETTINGS_EMAIL_DEVICE_ERROR',
};

const googleGuideStepKeys = [1, 2, 3, 4].map((step) => `SETTINGS_EMAIL_GUIDE_GOOGLE_STEP_${step}`);
const microsoftGuideStepKeys = [1, 2, 3, 4].map(
	(step) => `SETTINGS_EMAIL_GUIDE_MICROSOFT_STEP_${step}`
);

const providerOptions: { value: EmailAiProvider; labelKey: string }[] = [
	{ value: 'ollama', labelKey: 'SETTINGS_EMAIL_AI_PROVIDER_OLLAMA' },
	{ value: 'auto', labelKey: 'SETTINGS_EMAIL_AI_PROVIDER_AUTO' },
	{ value: 'openai', labelKey: 'SETTINGS_EMAIL_AI_PROVIDER_OPENAI' },
	{ value: 'anthropic', labelKey: 'SETTINGS_EMAIL_AI_PROVIDER_ANTHROPIC' },
];

const EmailSettingsSection = ({ className = '' }: EmailSettingsSectionProps) => {
	const {
		t,
		accounts,
		isLoading,
		isIntegrationEnabled,
		isGoogleConfigured,
		isMicrosoftConfigured,
		hasStatusError,
		statusError,
		retryStatus,
		pendingSyncToggleAccountId,
		pendingRemovalAccountId,
		hasError,
		loadErrorMessage,
		deviceCode,
		deviceStatus,
		isAwaitingGoogleLink,
		stopAwaitingGoogleLink,
		syncingAccountId,
		aiProvider,
		isProviderLoading,
		hasProviderError,
		providerError,
		retryProvider,
		isProviderSaving,
		handleLinkGoogle,
		handleLinkMicrosoft,
		handleToggleSync,
		handleSyncNow,
		handleRemove,
		handleChangeProvider,
	} = useEmailSettings();

	const appLanguageTag = useAppLanguageTag();
	const [accountPendingRemoval, setAccountPendingRemoval] = useState<EmailAccountDto | null>(
		null
	);

	const isProviderConfigured = (provider: EmailProvider): boolean =>
		provider === 'google' ? isGoogleConfigured : isMicrosoftConfigured;

	const relinkAccount = (provider: EmailProvider) =>
		void (provider === 'google' ? handleLinkGoogle() : handleLinkMicrosoft());

	const [cloudProviderPendingConfirmation, setCloudProviderPendingConfirmation] =
		useState<EmailAiProvider | null>(null);

	const requestProviderChange = (provider: EmailAiProvider) => {
		if (isCloudEmailProvider(provider)) {
			setCloudProviderPendingConfirmation(provider);
			return;
		}
		void handleChangeProvider(provider);
	};

	const cancelCloudProvider = () => setCloudProviderPendingConfirmation(null);

	const confirmCloudProvider = () => {
		if (!cloudProviderPendingConfirmation) return;
		void handleChangeProvider(cloudProviderPendingConfirmation);
		setCloudProviderPendingConfirmation(null);
	};

	const cancelRemoval = () => setAccountPendingRemoval(null);

	const confirmRemoval = () => {
		if (!accountPendingRemoval) return;
		void handleRemove(accountPendingRemoval.id);
		setAccountPendingRemoval(null);
	};

	const lastSyncText = (account: EmailAccountDto): string =>
		account.last_sync_at
			? t('SETTINGS_EMAIL_LAST_SYNC', {
					time: formatDateTime(account.last_sync_at, appLanguageTag),
				})
			: t('SETTINGS_EMAIL_NEVER_SYNCED');

	const isAccountBusy = (account: EmailAccountDto): boolean =>
		pendingSyncToggleAccountId === account.id || pendingRemovalAccountId === account.id;

	const isSyncNowDisabled = (account: EmailAccountDto): boolean =>
		!account.sync_enabled ||
		account.status === 'reauth_required' ||
		syncingAccountId === account.id;

	const sectionClassName = `${className} ${styles.section}`.trim();

	const sectionHeader = (
		<div className={styles.header}>
			<h2 className={styles.title}>{t('SETTINGS_EMAIL_TITLE')}</h2>
			<p className={styles.description}>{t('SETTINGS_EMAIL_HELP')}</p>
		</div>
	);

	if (isLoading) {
		return (
			<section className={sectionClassName}>
				{sectionHeader}
				<CircularProgress size={20} />
			</section>
		);
	}

	if (hasStatusError) {
		return (
			<section className={sectionClassName}>
				{sectionHeader}
				<SettingsSectionLoadError
					error={statusError}
					fallbackMessageKey="ERROR_EMAIL_STATUS_LOAD"
					onRetry={retryStatus}
				/>
			</section>
		);
	}

	if (!isIntegrationEnabled) {
		return (
			<section className={sectionClassName}>
				{sectionHeader}
				<Alert severity="warning">{t('SETTINGS_EMAIL_DISABLED')}</Alert>
			</section>
		);
	}

	return (
		<section className={sectionClassName}>
			{sectionHeader}
			{hasError ? <Alert severity="error">{loadErrorMessage}</Alert> : null}
			<div className={styles.actions}>
				<div className={styles.linkAction}>
					<Button
						variant="contained"
						onClick={() => void handleLinkGoogle()}
						disabled={!isGoogleConfigured}
					>
						{t('SETTINGS_EMAIL_ADD_GOOGLE')}
					</Button>
					{isGoogleConfigured ? null : (
						<span className={styles.notConfiguredReason}>
							{t('SETTINGS_EMAIL_GOOGLE_NOT_CONFIGURED')}
						</span>
					)}
				</div>
				<div className={styles.linkAction}>
					<Button
						variant="contained"
						onClick={() => void handleLinkMicrosoft()}
						disabled={!isMicrosoftConfigured}
					>
						{t('SETTINGS_EMAIL_ADD_MICROSOFT')}
					</Button>
					{isMicrosoftConfigured ? null : (
						<span className={styles.notConfiguredReason}>
							{t('SETTINGS_EMAIL_MICROSOFT_NOT_CONFIGURED')}
						</span>
					)}
				</div>
			</div>
			<EmailLinkGuide
				title={t('SETTINGS_EMAIL_GUIDE_GOOGLE_TITLE')}
				steps={googleGuideStepKeys.map((stepKey) => t(stepKey))}
			/>
			<EmailLinkGuide
				title={t('SETTINGS_EMAIL_GUIDE_MICROSOFT_TITLE')}
				steps={microsoftGuideStepKeys.map((stepKey) => t(stepKey))}
			/>
			{isAwaitingGoogleLink ? (
				<Alert
					severity="info"
					action={
						<Button color="inherit" size="small" onClick={stopAwaitingGoogleLink}>
							{t('SETTINGS_EMAIL_GOOGLE_STOP_AWAITING')}
						</Button>
					}
				>
					{t('SETTINGS_EMAIL_GOOGLE_AWAITING')}
				</Alert>
			) : null}
			{deviceCode && deviceStatus ? (
				<Alert severity={deviceStatus === 'linked' ? 'success' : 'info'}>
					<div className={styles.deviceCode}>
						<span>{deviceCode.message}</span>
						<span className={styles.userCode}>{deviceCode.user_code}</span>
						<Link href={deviceCode.verification_uri} target="_blank" rel="noopener">
							{deviceCode.verification_uri}
						</Link>
						<span>{t(deviceStatusKeyByStatus[deviceStatus])}</span>
					</div>
				</Alert>
			) : null}
			<div className={styles.providerField}>
				{isProviderLoading ? <CircularProgress size={20} /> : null}
				{hasProviderError ? (
					<SettingsSectionLoadError
						error={providerError}
						fallbackMessageKey="ERROR_EMAIL_AI_PROVIDER_LOAD"
						onRetry={retryProvider}
					/>
				) : null}
				{aiProvider ? (
					<>
						<TextField
							select
							size="small"
							label={t('SETTINGS_EMAIL_AI_PROVIDER')}
							value={aiProvider}
							disabled={isProviderSaving}
							helperText={t('SETTINGS_EMAIL_AI_PROVIDER_HELP')}
							onChange={(event) =>
								requestProviderChange(event.target.value as EmailAiProvider)
							}
						>
							{providerOptions.map((option) => (
								<MenuItem key={option.value} value={option.value}>
									{t(option.labelKey)}
								</MenuItem>
							))}
						</TextField>
						{isCloudEmailProvider(aiProvider) ? (
							<Alert severity="warning">
								{t('SETTINGS_EMAIL_AI_PROVIDER_PRIVACY_WARNING')}
							</Alert>
						) : null}
					</>
				) : null}
			</div>
			{accounts.length === 0 ? (
				<Alert severity="warning">{t('SETTINGS_EMAIL_NO_ACCOUNTS')}</Alert>
			) : (
				accounts.map((account) => (
					<div key={account.id} className={styles.row}>
						<div className={styles.entry}>
							<span className={styles.address}>
								{account.address}
								<Chip
									size="small"
									variant="outlined"
									label={t(providerKeyByEmailProvider[account.provider])}
								/>
								<Chip
									size="small"
									color={account.status === 'linked' ? 'success' : 'warning'}
									variant="outlined"
									label={t(statusKeyByAccountStatus[account.status])}
								/>
							</span>
							<span className={styles.lastSync}>{lastSyncText(account)}</span>
							{account.last_error ? (
								<span className={styles.lastError}>{account.last_error}</span>
							) : null}
						</div>
						<Switch
							checked={account.sync_enabled}
							onChange={(_, checked) => void handleToggleSync(account.id, checked)}
							disabled={isAccountBusy(account)}
							slotProps={{
								input: { 'aria-label': t('SETTINGS_EMAIL_SYNC_ENABLED') },
							}}
						/>
						{account.status === 'reauth_required' ? (
							<Button
								variant="outlined"
								onClick={() => relinkAccount(account.provider)}
								disabled={
									isAccountBusy(account) ||
									!isProviderConfigured(account.provider)
								}
							>
								{t('SETTINGS_EMAIL_RELINK')}
							</Button>
						) : null}
						<Button
							variant="outlined"
							onClick={() => void handleSyncNow(account.id)}
							disabled={isAccountBusy(account) || isSyncNowDisabled(account)}
						>
							{t('SETTINGS_EMAIL_SYNC_NOW')}
						</Button>
						<Button
							variant="text"
							color="error"
							onClick={() => setAccountPendingRemoval(account)}
							disabled={isAccountBusy(account)}
						>
							{t('SETTINGS_EMAIL_REMOVE')}
						</Button>
					</div>
				))
			)}
			<ConfirmDialog
				isOpen={cloudProviderPendingConfirmation !== null}
				title={t('SETTINGS_EMAIL_AI_PROVIDER_CLOUD_CONFIRM_TITLE')}
				message={t('SETTINGS_EMAIL_AI_PROVIDER_PRIVACY_WARNING')}
				confirmLabel={t('SETTINGS_EMAIL_AI_PROVIDER_CLOUD_CONFIRM')}
				onCancel={cancelCloudProvider}
				onConfirm={confirmCloudProvider}
			/>
			<ConfirmDialog
				isOpen={accountPendingRemoval !== null}
				title={t('SETTINGS_EMAIL_REMOVE_CONFIRM_TITLE')}
				message={t('SETTINGS_EMAIL_REMOVE_CONFIRM_MESSAGE', {
					address: accountPendingRemoval?.address ?? '',
				})}
				confirmLabel={t('SETTINGS_EMAIL_REMOVE')}
				isDestructive
				onCancel={cancelRemoval}
				onConfirm={confirmRemoval}
			/>
		</section>
	);
};

export default EmailSettingsSection;
