import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import TestPathAction from './TestPathAction';
import { apiBase } from '@/service';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const renderAction = (path: string) => {
	const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<TestPathAction path={path} kind="cold_tier" />
		</QueryClientProvider>
	);
};

describe('components/settings/TestPathAction', () => {
	afterEach(() => {
		jest.restoreAllMocks();
	});

	it('renders without a mocked backend and reports the failure instead of crashing', async () => {
		renderAction('/mnt/frio');

		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_STORAGE_TEST_PATH' }));

		expect(await screen.findByText('SETTINGS_STORAGE_TEST_PATH_ERROR')).toBeInTheDocument();
	});

	it('is disabled while the path is blank', () => {
		renderAction('   ');

		expect(screen.getByRole('button', { name: 'SETTINGS_STORAGE_TEST_PATH' })).toBeDisabled();
	});

	it('posts the trimmed path and kind to /storage-paths/check and shows the usable verdict', async () => {
		const postSpy = jest
			.spyOn(apiBase, 'post')
			.mockResolvedValue({ data: { ok: true, message: 'O caminho pode ser usado.' } });
		renderAction('  /mnt/frio  ');

		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_STORAGE_TEST_PATH' }));

		expect(await screen.findByText('O caminho pode ser usado.')).toBeInTheDocument();
		expect(postSpy).toHaveBeenCalledWith('/storage-paths/check', {
			path: '/mnt/frio',
			kind: 'cold_tier',
		});
	});

	it('shows the server reason when the path is not usable', async () => {
		jest.spyOn(apiBase, 'post').mockResolvedValue({
			data: { ok: false, message: 'O caminho se sobrepõe à raiz de armazenamento "Casa".' },
		});
		renderAction('/mnt/casa/frio');

		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_STORAGE_TEST_PATH' }));

		expect(
			await screen.findByText('O caminho se sobrepõe à raiz de armazenamento "Casa".')
		).toBeInTheDocument();
	});

	it('treats a malformed verdict as a failure', async () => {
		jest.spyOn(apiBase, 'post').mockResolvedValue({ data: 'ok' });
		renderAction('/mnt/frio');

		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_STORAGE_TEST_PATH' }));

		expect(await screen.findByText('SETTINGS_STORAGE_TEST_PATH_ERROR')).toBeInTheDocument();
	});
});
