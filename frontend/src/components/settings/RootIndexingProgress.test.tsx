import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import RootIndexingProgress from './RootIndexingProgress';
import { apiBase } from '@/service';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, variables?: Record<string, string>) =>
			variables ? `${key} ${JSON.stringify(variables)}` : key,
	}),
}));

const jobWith = (status: string, progressPercent: number, lastError = '') => ({
	id: 6732,
	status,
	last_error: lastError,
	progress: { progress: progressPercent },
});

const renderProgress = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	const invalidateSpy = jest.spyOn(client, 'invalidateQueries');
	render(
		<QueryClientProvider client={client}>
			<RootIndexingProgress rootId={4} jobId={6732} />
		</QueryClientProvider>
	);
	return { invalidateSpy };
};

describe('components/settings/RootIndexingProgress', () => {
	afterEach(() => {
		jest.restoreAllMocks();
	});

	it('renders without a mocked backend and reports the progress as unavailable', async () => {
		renderProgress();

		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_INDEXING_UNKNOWN')).toBeInTheDocument();
	});

	it('polls the job and shows its percentage while it runs', async () => {
		const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: jobWith('running', 40) });
		renderProgress();

		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_INDEXING {"percent":"40"}')).toBeInTheDocument();
		expect(screen.getByRole('progressbar')).toBeInTheDocument();
		expect(getSpy).toHaveBeenCalledWith('/jobs/6732');
	});

	it('announces the end and refreshes the root facts', async () => {
		jest.spyOn(apiBase, 'get').mockResolvedValue({ data: jobWith('completed', 100) });
		const { invalidateSpy } = renderProgress();

		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_INDEXING_DONE')).toBeInTheDocument();
		await waitFor(() =>
			expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['storage-roots', 4] })
		);
	});

	it('shows the server reason when the indexing failed', async () => {
		jest.spyOn(apiBase, 'get').mockResolvedValue({ data: jobWith('failed', 50, 'disco desconectado') });
		renderProgress();

		expect(await screen.findByText('disco desconectado')).toBeInTheDocument();
	});

	it('treats a malformed job as still pending without crashing', async () => {
		jest.spyOn(apiBase, 'get').mockResolvedValue({ data: 'ok' });
		renderProgress();

		expect(await screen.findByText('SETTINGS_STORAGE_ROOTS_INDEXING {"percent":"0"}')).toBeInTheDocument();
	});
});
