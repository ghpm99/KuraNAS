import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import LibrarySettingsSection from './LibrarySettingsSection';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

describe('components/settings/LibrarySettingsSection (render without mocked services)', () => {
	it('renders without a backend and shows no editable rows', async () => {
		const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

		render(
			<QueryClientProvider client={client}>
				<SnackbarProvider>
					<LibrarySettingsSection />
				</SnackbarProvider>
			</QueryClientProvider>
		);

		expect(screen.getByText('SETTINGS_LIBRARIES_TITLE')).toBeInTheDocument();
		expect(await screen.findByText('SETTINGS_LIBRARIES_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryAllByRole('textbox')).toHaveLength(0);
	});
});
