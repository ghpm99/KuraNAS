import { FormHelperText } from '@mui/material';

type SettingsFieldErrorProps = {
    message?: string;
};

const SettingsFieldError = ({ message }: SettingsFieldErrorProps) =>
    message ? <FormHelperText error>{message}</FormHelperText> : null;

export default SettingsFieldError;
