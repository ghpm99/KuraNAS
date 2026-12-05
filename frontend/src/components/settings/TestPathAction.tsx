import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import { useMutation } from '@tanstack/react-query';
import { useEffect } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { checkStoragePath } from '@/service/storagePaths';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { CheckStoragePathResultDto, StorageAreaKind } from '@/types/storagePaths';

type CheckPath = (path: string) => Promise<CheckStoragePathResultDto>;

type TestPathActionProps = {
	path: string;
	isDisabled?: boolean;
} & ({ kind: StorageAreaKind; checkPath?: undefined } | { checkPath: CheckPath; kind?: undefined });

const fullRowSx = { gridColumn: '1 / -1' };

const isVerdict = (verdict: unknown): verdict is CheckStoragePathResultDto => {
	const candidate = verdict as Partial<CheckStoragePathResultDto> | undefined;
	return typeof candidate?.ok === 'boolean' && typeof candidate.message === 'string';
};

const TestPathAction = ({ path, kind, checkPath, isDisabled = false }: TestPathActionProps) => {
	const { t } = useI18n();
	const checkMutation = useMutation({
		mutationFn: (pathToCheck: string) =>
			checkPath ? checkPath(pathToCheck) : checkStoragePath({ path: pathToCheck, kind }),
	});
	const { reset } = checkMutation;
	const trimmedPath = path.trim();

	useEffect(() => {
		reset();
	}, [trimmedPath, reset]);

	const verdict = checkMutation.data;
	const hasVerdict = checkMutation.isSuccess && isVerdict(verdict);
	const hasFailed = checkMutation.isError || (checkMutation.isSuccess && !isVerdict(verdict));

	return (
		<>
			<Button
				variant="outlined"
				sx={{ alignSelf: 'flex-start' }}
				onClick={() => checkMutation.mutate(trimmedPath)}
				disabled={isDisabled || trimmedPath.length === 0 || checkMutation.isPending}
			>
				{t('SETTINGS_STORAGE_TEST_PATH')}
			</Button>
			{hasVerdict ? (
				<Alert severity={verdict.ok ? 'success' : 'warning'} role="status" sx={fullRowSx}>
					{verdict.message}
				</Alert>
			) : null}
			{hasFailed ? (
				<Alert severity="error" role="status" sx={fullRowSx}>
					{extractBackendErrorMessage(checkMutation.error) ?? t('SETTINGS_STORAGE_TEST_PATH_ERROR')}
				</Alert>
			) : null}
		</>
	);
};

export default TestPathAction;
