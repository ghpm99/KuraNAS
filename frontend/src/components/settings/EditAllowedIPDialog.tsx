import { useState } from 'react';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { AllowedIPDto } from '@/types/accessControl';
import styles from './AccessControlSettingsSection.module.css';

type EditAllowedIPDialogProps = {
	entry: AllowedIPDto | null;
	cidrErrorMessage?: string;
	isSaving: boolean;
	onCidrChange: () => void;
	onCancel: () => void;
	onSave: (cidr: string, label: string) => void;
};

type EditAllowedIPFormProps = Omit<EditAllowedIPDialogProps, 'entry'> & { entry: AllowedIPDto };

const EditAllowedIPForm = ({
	entry,
	cidrErrorMessage,
	isSaving,
	onCidrChange,
	onCancel,
	onSave,
}: EditAllowedIPFormProps) => {
	const { t } = useI18n();
	const [cidr, setCidr] = useState(entry.cidr);
	const [label, setLabel] = useState(entry.label ?? '');

	return (
		<>
			<DialogTitle>{t('SETTINGS_ACCESS_CONTROL_EDIT_TITLE')}</DialogTitle>
			<DialogContent>
				<div className={styles.editForm}>
					<TextField
						size="small"
						label={t('SETTINGS_ACCESS_CONTROL_CIDR_LABEL')}
						value={cidr}
						onChange={(event) => {
							setCidr(event.target.value);
							onCidrChange();
						}}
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
				</div>
			</DialogContent>
			<DialogActions>
				<Button onClick={onCancel} disabled={isSaving}>
					{t('ACTION_CANCEL')}
				</Button>
				<Button
					variant="contained"
					onClick={() => onSave(cidr, label)}
					disabled={isSaving || cidr.trim().length === 0}
				>
					{t('SETTINGS_ACCESS_CONTROL_EDIT_SAVE')}
				</Button>
			</DialogActions>
		</>
	);
};

const EditAllowedIPDialog = ({ entry, onCancel, ...formProps }: EditAllowedIPDialogProps) => (
	<Dialog open={entry !== null} onClose={onCancel} maxWidth="xs" fullWidth>
		{entry ? <EditAllowedIPForm key={entry.id} entry={entry} onCancel={onCancel} {...formProps} /> : null}
	</Dialog>
);

export default EditAllowedIPDialog;
