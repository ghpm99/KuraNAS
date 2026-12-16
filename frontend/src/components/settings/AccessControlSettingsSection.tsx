import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import ErrorState from '@/components/errorState/errorState';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import EditAllowedIPDialog from './EditAllowedIPDialog';
import useAccessControlSettings, { type PendingEntryAction } from './useAccessControlSettings';
import styles from './AccessControlSettingsSection.module.css';
import type { AllowedIPDto } from '@/types/accessControl';

type CurrentDeviceAccess = {
	isClientAllowed: boolean;
	isClientLoopback: boolean;
	clientMatchedEntry: AllowedIPDto | null;
};

const describeCurrentDeviceAccess = (
	{ isClientAllowed, isClientLoopback, clientMatchedEntry }: CurrentDeviceAccess,
	t: (key: string, params?: Record<string, string>) => string
): string => {
	if (isClientLoopback) {
		return t('SETTINGS_ACCESS_CONTROL_DEVICE_LOOPBACK');
	}
	if (isClientAllowed && clientMatchedEntry) {
		return t('SETTINGS_ACCESS_CONTROL_DEVICE_ALLOWED_BY', {
			entry: clientMatchedEntry.label || clientMatchedEntry.cidr,
		});
	}
	return t('SETTINGS_ACCESS_CONTROL_DEVICE_NOT_ALLOWED');
};

const pendingActionTitleKey = (pendingAction: PendingEntryAction): string => {
	if (pendingAction.kind === 'disable') {
		return 'SETTINGS_ACCESS_CONTROL_DISABLE_CURRENT_TITLE';
	}
	return 'SETTINGS_ACCESS_CONTROL_REMOVE_TITLE';
};

const pendingActionMessageKey = (pendingAction: PendingEntryAction): string => {
	if (pendingAction.kind === 'disable') {
		return 'SETTINGS_ACCESS_CONTROL_DISABLE_CURRENT_MESSAGE';
	}
	if (pendingAction.isCurrentDevice) {
		return 'SETTINGS_ACCESS_CONTROL_REMOVE_CURRENT_MESSAGE';
	}
	return 'SETTINGS_ACCESS_CONTROL_REMOVE_MESSAGE';
};

type EntryAddedAtProps = {
	createdAt?: string;
	t: (key: string, params?: Record<string, string>) => string;
};

const EntryAddedAt = ({ createdAt, t }: EntryAddedAtProps) => {
	const formatRelativeDate = useFormatRelativeDate();
	const addedAt = formatRelativeDate(createdAt);
	if (!addedAt) {
		return null;
	}
	return (
		<span className={styles.label}>
			{t('SETTINGS_ACCESS_CONTROL_ADDED_AT', { date: addedAt })}
		</span>
	);
};

type AccessControlSettingsSectionProps = {
	className?: string;
};

const AccessControlSettingsSection = ({ className = '' }: AccessControlSettingsSectionProps) => {
	const {
		t,
		entries,
		clientIP,
		isClientAllowed,
		isClientLoopback,
		clientMatchedEntry,
		isLoading,
		isSaving,
		hasError,
		loadErrorMessage,
		retryLoad,
		hasClientIPError,
		clientIPErrorMessage,
		retryClientIP,
		cidr,
		cidrErrorMessage,
		label,
		setCidr,
		setLabel,
		handleAdd,
		handleAddCurrentDevice,
		handleToggle,
		requestRemoval,
		pendingAction,
		cancelPendingAction,
		confirmPendingAction,
		editingEntry,
		editCidrErrorMessage,
		requestEdit,
		cancelEdit,
		clearEditCidrError,
		saveEdit,
	} = useAccessControlSettings();

	const sectionClassName = `${className} ${styles.section}`.trim();

	const header = (
		<div className={styles.header}>
			<h2 className={styles.title}>{t('SETTINGS_ACCESS_CONTROL_TITLE')}</h2>
			<p className={styles.description}>{t('SETTINGS_ACCESS_CONTROL_DESCRIPTION')}</p>
		</div>
	);

	if (isLoading) {
		return (
			<section className={sectionClassName}>
				{header}
				<div className={styles.loading} role="status">
					<CircularProgress size={20} />
					<span>{t('SETTINGS_ACCESS_CONTROL_LOADING')}</span>
				</div>
			</section>
		);
	}

	if (hasError) {
		return (
			<section className={sectionClassName}>
				{header}
				<ErrorState
					title={t('SETTINGS_ACCESS_CONTROL_LOAD_ERROR')}
					backendMessage={loadErrorMessage}
					onRetry={retryLoad}
				/>
			</section>
		);
	}

	return (
		<section className={sectionClassName}>
			{header}
			{hasClientIPError ? (
				<ErrorState
					title={t('SETTINGS_ACCESS_CONTROL_CLIENT_IP_LOAD_ERROR')}
					backendMessage={clientIPErrorMessage}
					onRetry={retryClientIP}
				/>
			) : null}
			{clientIP ? (
				<div className={styles.clientIp}>
					<span>{t('SETTINGS_ACCESS_CONTROL_YOUR_IP', { ip: clientIP })}</span>
					<span className={styles.clientStatus}>
						{describeCurrentDeviceAccess(
							{ isClientAllowed, isClientLoopback, clientMatchedEntry },
							t
						)}
					</span>
					{isClientAllowed ? null : (
						<Button
							variant="outlined"
							size="small"
							onClick={() => void handleAddCurrentDevice()}
							disabled={isSaving}
						>
							{t('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')}
						</Button>
					)}
				</div>
			) : null}
			<div className={styles.form}>
				<TextField
					size="small"
					label={t('SETTINGS_ACCESS_CONTROL_CIDR_LABEL')}
					value={cidr}
					onChange={(event) => setCidr(event.target.value)}
					error={Boolean(cidrErrorMessage)}
					helperText={cidrErrorMessage}
					disabled={isSaving}
				/>
				<TextField
					size="small"
					label={t('SETTINGS_ACCESS_CONTROL_LABEL_LABEL')}
					value={label}
					onChange={(event) => setLabel(event.target.value)}
					disabled={isSaving}
				/>
				<Button
					variant="contained"
					onClick={() => void handleAdd()}
					disabled={isSaving || cidr.trim().length === 0}
				>
					{t('SETTINGS_ACCESS_CONTROL_ADD')}
				</Button>
			</div>
			{entries.length === 0 ? (
				<Alert severity="warning">{t('SETTINGS_ACCESS_CONTROL_EMPTY')}</Alert>
			) : (
				entries.map((entry) => (
					<div key={entry.id} className={styles.row}>
						<div className={styles.entry}>
							<span className={styles.cidr}>{entry.cidr}</span>
							{entry.label ? (
								<span className={styles.label}>{entry.label}</span>
							) : null}
							<EntryAddedAt createdAt={entry.created_at} t={t} />
							{entry.id === clientMatchedEntry?.id ? (
								<Chip
									size="small"
									color="primary"
									label={t('SETTINGS_ACCESS_CONTROL_THIS_DEVICE')}
								/>
							) : null}
						</div>
						<Switch
							checked={entry.enabled}
							onChange={(_, checked) => void handleToggle(entry, checked)}
							disabled={isSaving}
							slotProps={{
								input: { 'aria-label': t('SETTINGS_ACCESS_CONTROL_ENABLED') },
							}}
						/>
						<Button
							variant="text"
							onClick={() => requestEdit(entry)}
							disabled={isSaving}
						>
							{t('SETTINGS_ACCESS_CONTROL_EDIT')}
						</Button>
						<Button
							variant="text"
							color="error"
							onClick={() => requestRemoval(entry)}
							disabled={isSaving}
						>
							{t('SETTINGS_ACCESS_CONTROL_REMOVE')}
						</Button>
					</div>
				))
			)}
			<EditAllowedIPDialog
				entry={editingEntry}
				cidrErrorMessage={editCidrErrorMessage}
				isSaving={isSaving}
				onCidrChange={clearEditCidrError}
				onCancel={cancelEdit}
				onSave={(cidrValue, labelValue) => void saveEdit(cidrValue, labelValue)}
			/>
			<ConfirmDialog
				isOpen={pendingAction !== null}
				title={pendingAction ? t(pendingActionTitleKey(pendingAction)) : ''}
				message={
					pendingAction
						? t(pendingActionMessageKey(pendingAction), {
							  entry: pendingAction.entry.label || pendingAction.entry.cidr,
						  })
						: ''
				}
				confirmLabel={t(
					pendingAction?.kind === 'disable'
						? 'SETTINGS_ACCESS_CONTROL_DISABLE'
						: 'SETTINGS_ACCESS_CONTROL_REMOVE'
				)}
				isDestructive
				isConfirming={isSaving}
				onCancel={cancelPendingAction}
				onConfirm={() => void confirmPendingAction()}
			/>
		</section>
	);
};

export default AccessControlSettingsSection;
