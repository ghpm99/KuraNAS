import { apiBase } from '@/service';
import type {
	CreateStorageRootRequest,
	StorageRootDto,
	StorageRootIndexedItemsDto,
	StorageRootSituationDto,
	StorageRootVolumeSpaceDto,
	UpdateStorageRootRequest,
} from '@/types/storageRoots';

export const getStorageRoots = async (): Promise<StorageRootDto[]> => {
	const response = await apiBase.get<StorageRootDto[]>('/storage-roots');
	if (response.data === null) {
		return [];
	}
	if (!Array.isArray(response.data)) {
		throw new Error('invalid storage roots response');
	}
	return response.data;
};

export const createStorageRoot = async (
	request: CreateStorageRootRequest
): Promise<StorageRootDto> => {
	const response = await apiBase.post<StorageRootDto>('/storage-roots', request);
	return response.data;
};

export const updateStorageRoot = async (
	id: number,
	request: UpdateStorageRootRequest
): Promise<StorageRootDto> => {
	const response = await apiBase.put<StorageRootDto>(`/storage-roots/${id}`, request);
	return response.data;
};

export const deleteStorageRoot = async (id: number): Promise<void> => {
	await apiBase.delete(`/storage-roots/${id}`);
};

export const getStorageRootSituation = async (id: number): Promise<StorageRootSituationDto> => {
	const response = await apiBase.get<StorageRootSituationDto>(`/storage-roots/${id}/situation`);
	return response.data;
};

export const getStorageRootIndexedItems = async (id: number): Promise<StorageRootIndexedItemsDto> => {
	const response = await apiBase.get<StorageRootIndexedItemsDto>(`/storage-roots/${id}/indexed-items`);
	return response.data;
};

export const getStorageRootVolumeSpace = async (id: number): Promise<StorageRootVolumeSpaceDto> => {
	const response = await apiBase.get<StorageRootVolumeSpaceDto>(`/storage-roots/${id}/volume-space`);
	return response.data;
};
