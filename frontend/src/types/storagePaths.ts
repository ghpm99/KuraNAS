export type StorageAreaKind = 'storage_root' | 'cold_tier' | 'backup_destination' | 'watch_folder';

export type CheckStoragePathRequest = {
	path: string;
	kind: StorageAreaKind;
};

export type CheckStoragePathResultDto = {
	ok: boolean;
	message: string;
};
