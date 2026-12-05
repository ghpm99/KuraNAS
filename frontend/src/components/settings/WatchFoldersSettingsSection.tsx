import { useRef } from 'react';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import CircularProgress from '@mui/material/CircularProgress';
import TextField from '@mui/material/TextField';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import EmptyState from '@/components/emptyState/emptyState';
import ErrorState from '@/components/errorState/errorState';
import TestPathAction from './TestPathAction';
import useWatchFoldersSettings from './useWatchFoldersSettings';
import WatchFolderRow from './WatchFolderRow';
import styles from './WatchFoldersSettingsSection.module.css';

type WatchFoldersSettingsSectionProps = {
	className?: string;
};

const WatchFoldersSettingsSection = ({ className = '' }: WatchFoldersSettingsSectionProps) => {
	const foldersState = useWatchFoldersSettings();
	const { t, folders, path, isAddingFolder, folderPendingRemoval } = foldersState;
	const pathInputRef = useRef<HTMLInputElement>(null);
	const sectionClassName = `${className} ${styles.section}`.trim();

	const header = (
		<div className={styles.header}>
			<h2 className={styles.title}>{t('SETTINGS_WATCH_FOLDERS_TITLE')}</h2>
			<p className={styles.description}>{t('SETTINGS_WATCH_FOLDERS_HELP')}</p>
		</div>
	);

	if (foldersState.isLoading) {
		return (
			<section className={sectionClassName}>
				{header}
				<CircularProgress size={20} />
			</section>
		);
	}

	if (foldersState.hasError) {
		return (
			<section className={sectionClassName}>
				{header}
				<ErrorState
					title={t('SETTINGS_WATCH_FOLDERS_LOAD_ERROR')}
					backendMessage={foldersState.loadErrorMessage}
					onRetry={foldersState.retryLoad}
				/>
			</section>
		);
	}

	return (
		<section className={sectionClassName}>
			{header}
			<div className={styles.form}>
				<TextField
					size="small"
					label={t('SETTINGS_WATCH_FOLDERS_PATH_LABEL')}
					inputRef={pathInputRef}
					value={path}
					onChange={(event) => foldersState.setPath(event.target.value)}
					disabled={isAddingFolder}
					error={foldersState.addErrorMessage !== undefined}
					helperText={foldersState.addErrorMessage}
				/>
				<TestPathAction path={path} kind="watch_folder" isDisabled={isAddingFolder} />
				<Button
					variant="contained"
					onClick={() => void foldersState.handleAdd()}
					disabled={isAddingFolder || path.trim().length === 0}
				>
					{t('SETTINGS_WATCH_FOLDERS_ADD')}
				</Button>
			</div>
			{folders.length === 0 ? (
				<EmptyState
					title={t('SETTINGS_WATCH_FOLDERS_EMPTY')}
					actions={
						<Button variant="outlined" onClick={() => pathInputRef.current?.focus()}>
							{t('SETTINGS_WATCH_FOLDERS_ADD')}
						</Button>
					}
				/>
			) : (
				folders.map((folder) => (
					<WatchFolderRow
						key={folder.id}
						t={t}
						folder={folder}
						isBusy={foldersState.isFolderBusy(folder.id)}
						onSetEnabled={(folderId, enabled) => void foldersState.handleSetEnabled(folderId, enabled)}
						onRequestRemoval={foldersState.requestRemoval}
					/>
				))
			)}
			<Alert severity="info">{t('SETTINGS_WATCH_FOLDERS_REMOVE_HINT')}</Alert>
			<ConfirmDialog
				isOpen={folderPendingRemoval !== null}
				title={t('SETTINGS_WATCH_FOLDERS_REMOVE_TITLE')}
				message={t('SETTINGS_WATCH_FOLDERS_REMOVE_MESSAGE', {
					label: folderPendingRemoval?.label || folderPendingRemoval?.path || '',
				})}
				confirmLabel={t('SETTINGS_WATCH_FOLDERS_REMOVE')}
				isDestructive
				isConfirming={foldersState.isRemoving}
				onCancel={foldersState.cancelRemoval}
				onConfirm={() => void foldersState.confirmRemoval()}
			/>
		</section>
	);
};

export default WatchFoldersSettingsSection;
