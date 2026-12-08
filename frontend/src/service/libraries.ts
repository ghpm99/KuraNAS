import { apiBase } from '@/service';
import type {
	CheckLibraryPathResultDto,
	LibraryCategory,
	LibraryDto,
	UpdateLibraryRequest,
} from '@/types/libraries';

export const getLibraries = async (): Promise<LibraryDto[]> => {
	const response = await apiBase.get<LibraryDto[]>('/libraries');
	if (response.data === null) {
		return [];
	}
	if (!Array.isArray(response.data)) {
		throw new Error('invalid libraries response');
	}
	return response.data;
};

export const updateLibrary = async (
	category: LibraryCategory,
	request: UpdateLibraryRequest
): Promise<LibraryDto> => {
	const response = await apiBase.put<LibraryDto>(`/libraries/${encodeURIComponent(category)}`, request);
	return response.data;
};

export const checkLibraryPath = async (
	category: LibraryCategory,
	path: string
): Promise<CheckLibraryPathResultDto> => {
	const request: UpdateLibraryRequest = { path };
	const response = await apiBase.post<CheckLibraryPathResultDto>(
		`/libraries/${encodeURIComponent(category)}/check`,
		request
	);
	return response.data;
};
