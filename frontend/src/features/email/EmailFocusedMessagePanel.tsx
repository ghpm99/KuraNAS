import { Button } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import EmailMessageDetails from './EmailMessageDetails';
import styles from './EmailScreen.module.css';

type EmailFocusedMessagePanelProps = {
	messageId: number;
	onClose: () => void;
};

const EmailFocusedMessagePanel = ({ messageId, onClose }: EmailFocusedMessagePanelProps) => {
	const { t } = useI18n();
	const titleId = `email-focused-message-title-${messageId}`;

	return (
		<section className={styles.focusedPanel} aria-labelledby={titleId}>
			<div className={styles.focusedPanelHeader}>
				<h2 id={titleId} className={styles.focusedPanelTitle}>
					{t('EMAIL_FOCUSED_MESSAGE_TITLE')}
				</h2>
				<Button size="small" onClick={onClose}>
					{t('EMAIL_FOCUSED_MESSAGE_CLOSE')}
				</Button>
			</div>
			<EmailMessageDetails messageId={messageId} />
		</section>
	);
};

export default EmailFocusedMessagePanel;
