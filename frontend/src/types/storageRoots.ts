export type StorageRootDto = {
	id: number;
	path: string;
	label: string;
	enabled: boolean;
	created_at: string;
};

export type CreateStorageRootRequest = {
	path: string;
	label?: string;
	enabled?: boolean;
};

export type UpdateStorageRootRequest = {
	label?: string;
	enabled?: boolean;
};

export type StorageRootSituation = 'active' | 'disabled' | 'unavailable';

export type StorageRootSituationDto = {
	situation: StorageRootSituation;
};

export type StorageRootIndexedItemsDto = {
	files: number;
	folders: number;
};

export type StorageRootVolumeSpaceDto = {
	total_bytes: number;
	available_bytes: number;
	used_bytes: number;
};
