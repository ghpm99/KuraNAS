export type WatchFolderSituation = 'active' | 'paused' | 'unavailable';

export type WatchFolderDto = {
	id: number;
	path: string;
	label: string;
	enabled: boolean;
	situation: WatchFolderSituation;
	lastScanAt?: string;
	importedCount: number;
};

export type CreateWatchFolderRequest = {
	path: string;
	label?: string;
};
