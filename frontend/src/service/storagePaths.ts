import { apiBase } from '@/service';
import type { CheckStoragePathRequest, CheckStoragePathResultDto } from '@/types/storagePaths';

export const checkStoragePath = async (
	request: CheckStoragePathRequest
): Promise<CheckStoragePathResultDto> => {
	const response = await apiBase.post<CheckStoragePathResultDto>('/storage-paths/check', request);
	return response.data;
};
