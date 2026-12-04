import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import StorageRootFacts from './StorageRootFacts';
import { apiBase } from '@/service';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: Record<string, string>) =>
			variables ? `${key} ${JSON.stringify(variables)}` : key,
	}),
}));

const renderFacts = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<StorageRootFacts rootId={2} />
		</QueryClientProvider>
	);
};

const factsByUrl: Record<string, unknown> = {
	'/storage-roots/2/situation': { situation: 'unavailable' },
	'/storage-roots/2/indexed-items': { files: 677, folders: 184 },
	'/storage-roots/2/volume-space': { total_bytes: 2048, available_bytes: 1024, used_bytes: 1024 },
};

describe('components/settings/StorageRootFacts', () => {
	afterEach(() => {
		jest.restoreAllMocks();
	});

	it('renders without a mocked backend and shows each fact failing on its own', async () => {
		renderFacts();

		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_SITUATION_ERROR')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_ITEMS_ERROR')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_SPACE_ERROR')).toBeInTheDocument();
	});

	it('shows situation, indexed items and volume space from their own endpoints', async () => {
		jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => ({ data: factsByUrl[url] }));
		renderFacts();

		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_SITUATION_UNAVAILABLE')).toBeInTheDocument();
		expect(
			await screen.findByText('SETTINGS_STORAGE_ROOTS_ITEMS {"files":"677","folders":"184"}')
		).toBeInTheDocument();
		expect(
			await screen.findByText(
				'SETTINGS_STORAGE_ROOTS_SPACE {"used":"1.00 KB","available":"1.00 KB","total":"2.00 KB"}'
			)
		).toBeInTheDocument();
	});

	it('keeps the other facts when one endpoint answers with the server message or a bad payload', async () => {
		jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
			if (url.endsWith('/volume-space')) {
				throw { response: { data: { error: 'A raiz está indisponível' } } };
			}
			if (url.endsWith('/indexed-items')) {
				return { data: { files: 'muitos' } };
			}
			return { data: factsByUrl[url] };
		});
		renderFacts();

		expect(await screen.findByText('A raiz está indisponível')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_ITEMS_ERROR')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_SITUATION_UNAVAILABLE')).toBeInTheDocument();
	});
});
