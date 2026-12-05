import CircularProgress from '@mui/material/CircularProgress';
import ErrorState from '@/components/errorState/errorState';
import useLibrarySettings from './useLibrarySettings';
import LibraryRow from './LibraryRow';
import styles from './LibrarySettingsSection.module.css';

type LibrarySettingsSectionProps = {
	className?: string;
};

const LibrarySettingsSection = ({ className = '' }: LibrarySettingsSectionProps) => {
	const {
		t,
		libraries,
		isLoading,
		isCategorySaving,
		hasLoadError,
		loadErrorMessage,
		retryLoad,
		setPath,
		handleSave,
		getCategoryLabel,
	} = useLibrarySettings();

	const sectionClassName = `${className} ${styles.section}`.trim();
	const header = (
		<div className={styles.header}>
			<h2 className={styles.title}>{t('SETTINGS_LIBRARIES_TITLE')}</h2>
			<p className={styles.description}>{t('SETTINGS_LIBRARIES_DESCRIPTION')}</p>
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

	if (hasLoadError) {
		return (
			<section className={sectionClassName}>
				{header}
				<ErrorState
					title={t('SETTINGS_LIBRARIES_LOAD_ERROR')}
					backendMessage={loadErrorMessage}
					onRetry={retryLoad}
				/>
			</section>
		);
	}

	return (
		<section className={sectionClassName}>
			{header}
			{libraries.map((library) => (
				<LibraryRow
					key={library.category}
					category={library.category}
					categoryLabel={getCategoryLabel(library.category)}
					path={library.path}
					saveErrorMessage={library.saveErrorMessage}
					isSaving={isCategorySaving(library.category)}
					onPathChange={(path) => setPath(library.category, path)}
					onSave={() => void handleSave(library.category)}
				/>
			))}
		</section>
	);
};

export default LibrarySettingsSection;
