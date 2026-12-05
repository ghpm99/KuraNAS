import Avatar from '@mui/material/Avatar';
import Button from '@mui/material/Button';
import TextField from '@mui/material/TextField';
import { File, Image, Music, Video, type LucideIcon } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { checkLibraryPath } from '@/service/libraries';
import type { LibraryCategory } from '@/types/libraries';
import TestPathAction from './TestPathAction';
import styles from './LibrarySettingsSection.module.css';

const categoryIcons: Record<LibraryCategory, LucideIcon> = {
	images: Image,
	music: Music,
	videos: Video,
	documents: File,
};

type LibraryRowProps = {
	category: LibraryCategory;
	categoryLabel: string;
	path: string;
	saveErrorMessage?: string;
	isSaving: boolean;
	onPathChange: (path: string) => void;
	onSave: () => void;
};

const LibraryRow = ({
	category,
	categoryLabel,
	path,
	saveErrorMessage,
	isSaving,
	onPathChange,
	onSave,
}: LibraryRowProps) => {
	const { t } = useI18n();
	const CategoryIcon = categoryIcons[category];

	return (
		<div className={styles.row}>
			<div className={styles.category}>
				<Avatar className={styles.badge}>
					<CategoryIcon size={14} aria-hidden />
				</Avatar>
				<span>{categoryLabel}</span>
			</div>
			<TextField
				className={styles.input}
				size="small"
				label={t('SETTINGS_LIBRARY_PATH_LABEL')}
				value={path}
				onChange={(event) => onPathChange(event.target.value)}
				disabled={isSaving}
				error={saveErrorMessage !== undefined}
				helperText={saveErrorMessage}
			/>
			<Button
				variant="outlined"
				onClick={onSave}
				disabled={isSaving || path.trim().length === 0}
			>
				{t('SETTINGS_LIBRARY_SAVE')}
			</Button>
			<TestPathAction
				path={path}
				checkPath={(pathToCheck) => checkLibraryPath(category, pathToCheck)}
				isDisabled={isSaving}
			/>
		</div>
	);
};

export default LibraryRow;
