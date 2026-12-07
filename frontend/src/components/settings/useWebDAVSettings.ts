import useI18n from '@/components/i18n/provider/i18nContext';
import { getWebDAVStatus } from '@/service/accessControl';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { useQuery } from '@tanstack/react-query';
import { buildWebDAVMountAddresses } from './webDAVMountAddresses';

const useWebDAVSettings = () => {
	const { t } = useI18n();

	const statusQuery = useQuery({
		queryKey: ['webdav-status'],
		queryFn: getWebDAVStatus,
		retry: false,
	});

	return {
		t,
		isLoading: statusQuery.isLoading,
		hasError: statusQuery.isError,
		loadErrorMessage: extractBackendErrorMessage(statusQuery.error) ?? t('CONNECTION_BANNER_UNAVAILABLE'),
		retryLoad: () => void statusQuery.refetch(),
		isEnabled: statusQuery.data?.enabled === true,
		mountAddresses: buildWebDAVMountAddresses(window.location.origin, statusQuery.data?.path),
	};
};

export default useWebDAVSettings;
