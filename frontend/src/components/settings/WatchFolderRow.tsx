import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import type { WatchFolderDto, WatchFolderSituation } from '@/types/watchFolders';
import styles from './WatchFoldersSettingsSection.module.css';

type Translate = (key: string, options?: Record<string, string>) => string;

type WatchFolderRowProps = {
	t: Translate;
	folder: WatchFolderDto;
	isBusy: boolean;
	onSetEnabled: (folderId: number, enabled: boolean) => void;
	onRequestRemoval: (folder: WatchFolderDto) => void;
};

const situationLabelKeys: Record<WatchFolderSituation, string> = {
	active: 'SETTINGS_WATCH_FOLDERS_SITUATION_ACTIVE',
	paused: 'SETTINGS_WATCH_FOLDERS_SITUATION_PAUSED',
	unavailable: 'SETTINGS_WATCH_FOLDERS_SITUATION_UNAVAILABLE',
};

const situationColors: Record<WatchFolderSituation, 'success' | 'default' | 'warning'> = {
	active: 'success',
	paused: 'default',
	unavailable: 'warning',
};

const WatchFolderRow = ({ t, folder, isBusy, onSetEnabled, onRequestRemoval }: WatchFolderRowProps) => {
	const appLanguageTag = useAppLanguageTag();
	const lastScanText =
		folder.lastScanAt === undefined
			? t('SETTINGS_WATCH_FOLDERS_NEVER_SCANNED')
			: t('SETTINGS_WATCH_FOLDERS_LAST_SCAN', {
					date: formatDateTime(folder.lastScanAt, appLanguageTag),
				});

	return (
		<div className={styles.row}>
			<div className={styles.entry}>
				<span className={styles.label}>
					{folder.label === '' ? folder.path : folder.label}
					<Chip
						size="small"
						color={situationColors[folder.situation]}
						label={t(situationLabelKeys[folder.situation])}
					/>
				</span>
				{folder.label === '' ? null : <span className={styles.path}>{folder.path}</span>}
				<span className={styles.facts}>
					{lastScanText} · {t('SETTINGS_WATCH_FOLDERS_IMPORTED', { count: String(folder.importedCount) })}
				</span>
			</div>
			<Button variant="outlined" disabled={isBusy} onClick={() => onSetEnabled(folder.id, !folder.enabled)}>
				{t(folder.enabled ? 'SETTINGS_WATCH_FOLDERS_PAUSE' : 'SETTINGS_WATCH_FOLDERS_RESUME')}
			</Button>
			<Button variant="text" color="error" disabled={isBusy} onClick={() => onRequestRemoval(folder)}>
				{t('SETTINGS_WATCH_FOLDERS_REMOVE')}
			</Button>
		</div>
	);
};

export default WatchFolderRow;
