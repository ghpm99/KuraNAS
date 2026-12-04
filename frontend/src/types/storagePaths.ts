export type StorageAreaKind = 'storage_root' | 'cold_tier' | 'backup_destination';

export type CheckStoragePathRequest = {
	path: string;
	kind: StorageAreaKind;
};

export type CheckStoragePathResultDto = {
	ok: boolean;
	message: string;
};
