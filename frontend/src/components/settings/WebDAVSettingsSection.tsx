import Alert from '@mui/material/Alert';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import ErrorState from '@/components/errorState/errorState';
import useWebDAVSettings from './useWebDAVSettings';
import styles from './WebDAVSettingsSection.module.css';

type WebDAVSettingsSectionProps = {
	className?: string;
};

const WebDAVSettingsSection = ({ className = '' }: WebDAVSettingsSectionProps) => {
	const { t, isLoading, hasError, loadErrorMessage, retryLoad, isEnabled, mountAddresses } = useWebDAVSettings();
	const sectionClassName = `${className} ${styles.section}`.trim();

	const header = (
		<div className={styles.header}>
			<h2 className={styles.title}>{t('SETTINGS_WEBDAV_TITLE')}</h2>
			<p className={styles.description}>{t('SETTINGS_WEBDAV_DESCRIPTION')}</p>
		</div>
	);

	if (isLoading) {
		return (
			<section className={sectionClassName}>
				{header}
				<div className={styles.loading} role="status">
					<CircularProgress size={20} />
					<span>{t('SETTINGS_WEBDAV_LOADING')}</span>
				</div>
			</section>
		);
	}

	if (hasError) {
		return (
			<section className={sectionClassName}>
				{header}
				<ErrorState title={t('SETTINGS_WEBDAV_LOAD_ERROR')} backendMessage={loadErrorMessage} onRetry={retryLoad} />
			</section>
		);
	}

	return (
		<section className={sectionClassName}>
			{header}
			<div>
				{isEnabled ? (
					<Chip color="success" label={t('SETTINGS_WEBDAV_ENABLED')} />
				) : (
					<Chip variant="outlined" label={t('SETTINGS_WEBDAV_DISABLED')} />
				)}
			</div>
			{isEnabled ? (
				<>
					<p className={styles.description}>
						{t('SETTINGS_WEBDAV_ADDRESS_LABEL')}{' '}
						<span className={styles.address}>{mountAddresses.webAddress}</span>
					</p>
					<ul className={styles.instructions}>
						<li>{t('SETTINGS_WEBDAV_HOW_TO_WINDOWS', { address: mountAddresses.webAddress })}</li>
						<li>{t('SETTINGS_WEBDAV_HOW_TO_LINUX', { address: mountAddresses.linuxAddress })}</li>
						<li>{t('SETTINGS_WEBDAV_HOW_TO_ANDROID', { address: mountAddresses.webAddress })}</li>
					</ul>
				</>
			) : null}
			<Alert severity="info">{t('SETTINGS_WEBDAV_TOGGLE_HELP')}</Alert>
		</section>
	);
};

export default WebDAVSettingsSection;
