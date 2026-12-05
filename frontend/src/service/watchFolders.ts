import { apiBase } from '@/service';
import type {
	CreateWatchFolderRequest,
	WatchFolderDto,
	WatchFolderSituation,
} from '@/types/watchFolders';

const knownSituations: WatchFolderSituation[] = ['active', 'paused', 'unavailable'];

const isKnownSituation = (situation: unknown): situation is WatchFolderSituation =>
	knownSituations.includes(situation as WatchFolderSituation);

const normalizeWatchFolder = (payload: unknown): WatchFolderDto => {
	const raw = (payload ?? {}) as Record<string, unknown>;
	const enabled = raw.enabled === true;
	const fallbackSituation: WatchFolderSituation = enabled ? 'active' : 'paused';
	return {
		id: typeof raw.id === 'number' ? raw.id : 0,
		path: typeof raw.path === 'string' ? raw.path : '',
		label: typeof raw.label === 'string' ? raw.label : '',
		enabled,
		situation: isKnownSituation(raw.situation) ? raw.situation : fallbackSituation,
		lastScanAt:
			typeof raw.last_scan_at === 'string' && raw.last_scan_at !== '' ? raw.last_scan_at : undefined,
		importedCount: typeof raw.imported_count === 'number' ? raw.imported_count : 0,
	};
};

export const getWatchFolders = async (): Promise<WatchFolderDto[]> => {
	const response = await apiBase.get<unknown>('/watch-folders');
	if (!Array.isArray(response.data)) {
		return [];
	}
	return response.data.map(normalizeWatchFolder);
};

export const createWatchFolder = async (request: CreateWatchFolderRequest): Promise<WatchFolderDto> => {
	const response = await apiBase.post<unknown>('/watch-folders', request);
	return normalizeWatchFolder(response.data);
};

export const setWatchFolderEnabled = async (id: number, enabled: boolean): Promise<WatchFolderDto> => {
	const response = await apiBase.put<unknown>(`/watch-folders/${id}`, { enabled });
	return normalizeWatchFolder(response.data);
};

export const deleteWatchFolder = async (id: number): Promise<void> => {
	await apiBase.delete(`/watch-folders/${id}`);
};
