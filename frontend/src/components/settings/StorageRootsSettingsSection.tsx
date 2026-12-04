import { useRef, type RefObject } from 'react';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import EmptyState from '@/components/emptyState/emptyState';
import ErrorState from '@/components/errorState/errorState';
import type { StorageRootDto } from '@/types/storageRoots';
import ReindexScopeAction from './ReindexScopeAction';
import RootIndexingProgress from './RootIndexingProgress';
import StorageRootFacts from './StorageRootFacts';
import TestPathAction from './TestPathAction';
import useStorageRootsSettings from './useStorageRootsSettings';
import styles from './StorageRootsSettingsSection.module.css';

type StorageRootsSettingsSectionProps = {
	className?: string;
};

type StorageRootsState = ReturnType<typeof useStorageRootsSettings>;

type AddRootFormProps = Pick<
	StorageRootsState,
	't' | 'isAddingRoot' | 'path' | 'label' | 'setPath' | 'setLabel' | 'handleAdd'
> & {
	pathInputRef: RefObject<HTMLInputElement | null>;
};

const AddRootForm = ({
	t,
	isAddingRoot,
	path,
	label,
	setPath,
	setLabel,
	handleAdd,
	pathInputRef,
}: AddRootFormProps) => (
	<div className={styles.form}>
		<TextField
			size="small"
			label={t('SETTINGS_STORAGE_ROOTS_PATH_LABEL')}
			inputRef={pathInputRef}
			value={path}
			onChange={(event) => setPath(event.target.value)}
			disabled={isAddingRoot}
		/>
		<TextField
			size="small"
			label={t('SETTINGS_STORAGE_ROOTS_LABEL_LABEL')}
			value={label}
			onChange={(event) => setLabel(event.target.value)}
			disabled={isAddingRoot}
		/>
		<TestPathAction path={path} kind="storage_root" isDisabled={isAddingRoot} />
		<Button
			variant="contained"
			onClick={() => void handleAdd()}
			disabled={isAddingRoot || path.trim().length === 0}
		>
			{t('SETTINGS_STORAGE_ROOTS_ADD')}
		</Button>
	</div>
);

type RootRowProps = Pick<StorageRootsState, 't' | 'isRootBusy' | 'handleToggle' | 'requestRemoval'> & {
	root: StorageRootDto;
	isPrimary: boolean;
	indexingJobId?: number;
};

const RootRow = ({
	t,
	isRootBusy,
	handleToggle,
	requestRemoval,
	root,
	isPrimary,
	indexingJobId,
}: RootRowProps) => (
	<div className={styles.row}>
		<div className={styles.entry}>
			<span className={styles.label}>
				{root.label}
				{isPrimary ? (
					<Chip
						size="small"
						variant="outlined"
						label={t('SETTINGS_STORAGE_ROOTS_PRIMARY')}
						className={styles.primaryChip}
					/>
				) : null}
			</span>
			<span className={styles.path}>{root.path}</span>
			<StorageRootFacts rootId={root.id} />
			{indexingJobId === undefined ? null : (
				<RootIndexingProgress rootId={root.id} jobId={indexingJobId} />
			)}
		</div>
		<ReindexScopeAction
			scope={{ scope: 'root', rootId: root.id }}
			actionLabelKey="SETTINGS_REINDEX_ROOT"
			confirmTitleKey="SETTINGS_REINDEX_ROOT_TITLE"
			confirmMessageKey="SETTINGS_REINDEX_ROOT_MESSAGE"
		/>
		<Switch
			checked={root.enabled}
			onChange={(_, checked) => void handleToggle(root.id, checked)}
			disabled={isRootBusy(root.id) || isPrimary}
			slotProps={{
				input: { 'aria-label': t('SETTINGS_STORAGE_ROOTS_ENABLED') },
			}}
		/>
		<Button
			variant="text"
			color="error"
			onClick={() => requestRemoval(root)}
			disabled={isRootBusy(root.id) || isPrimary}
		>
			{t('SETTINGS_STORAGE_ROOTS_REMOVE')}
		</Button>
	</div>
);

const StorageRootsSettingsSection = ({ className = '' }: StorageRootsSettingsSectionProps) => {
	const rootsState = useStorageRootsSettings();
	const { t, roots, primaryRootId, isLoading, hasError, loadErrorMessage, retryLoad } = rootsState;
	const pathInputRef = useRef<HTMLInputElement>(null);
	const sectionClassName = `${className} ${styles.section}`.trim();

	const header = (
		<div className={styles.header}>
			<h2 className={styles.title}>{t('SETTINGS_STORAGE_ROOTS_TITLE')}</h2>
			<p className={styles.description}>{t('SETTINGS_STORAGE_ROOTS_DESCRIPTION')}</p>
		</div>
	);

	if (isLoading) {
		return (
			<section className={sectionClassName}>
				{header}
				<CircularProgress size={20} />
			</section>
		);
	}

	if (hasError) {
		return (
			<section className={sectionClassName}>
				{header}
				<ErrorState
					title={t('SETTINGS_STORAGE_ROOTS_LOAD_ERROR')}
					backendMessage={loadErrorMessage}
					onRetry={retryLoad}
				/>
			</section>
		);
	}

	return (
		<section className={sectionClassName}>
			{header}
			<AddRootForm {...rootsState} pathInputRef={pathInputRef} />
			{roots.length === 0 ? (
				<EmptyState
					title={t('SETTINGS_STORAGE_ROOTS_EMPTY')}
					actions={
						<Button variant="outlined" onClick={() => pathInputRef.current?.focus()}>
							{t('SETTINGS_STORAGE_ROOTS_ADD')}
						</Button>
					}
				/>
			) : (
				roots.map((root) => (
					<RootRow
						key={root.id}
						{...rootsState}
						root={root}
						isPrimary={root.id === primaryRootId}
						indexingJobId={rootsState.indexingJobIdsByRootId[root.id]}
					/>
				))
			)}
			<Alert severity="info">{t('SETTINGS_STORAGE_ROOTS_HELP')}</Alert>
			<ConfirmDialog
				isOpen={rootsState.rootPendingRemoval !== null}
				title={t('SETTINGS_STORAGE_ROOTS_REMOVE_TITLE')}
				message={t('SETTINGS_STORAGE_ROOTS_REMOVE_MESSAGE', {
					label: rootsState.rootPendingRemoval?.label ?? '',
				})}
				confirmLabel={t('SETTINGS_STORAGE_ROOTS_REMOVE')}
				isDestructive
				isConfirming={rootsState.isRemoving}
				onCancel={rootsState.cancelRemoval}
				onConfirm={() => void rootsState.confirmRemoval()}
			/>
		</section>
	);
};

export default StorageRootsSettingsSection;
