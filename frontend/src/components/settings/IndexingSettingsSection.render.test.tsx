import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import IndexingSettingsSection from './IndexingSettingsSection';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

type IndexingPreferences = Parameters<typeof IndexingSettingsSection>[0]['indexing'];

const renderWithoutBackend = (indexing: IndexingPreferences) =>
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <SnackbarProvider>
                <IndexingSettingsSection
                    indexing={indexing}
                    isWorkersEnabled
                    isDisabled={false}
                    onChange={jest.fn()}
                    onTextChange={jest.fn()}
                    onTextBlur={jest.fn()}
                />
            </SnackbarProvider>
        </QueryClientProvider>
    );

describe('components/settings/IndexingSettingsSection (render without mocked services)', () => {
    it('renders without a backend and shows each status block failing on its own', async () => {
        renderWithoutBackend({
            scan_on_startup: true,
            extract_metadata: true,
            generate_previews: true,
            index_document_text: true,
            scan_interval_hours: 24,
        });

        expect(screen.getByText('SETTINGS_SECTION_INDEXING')).toBeInTheDocument();
        expect(await screen.findByText('SETTINGS_INDEXING_STATUS_ERROR')).toBeInTheDocument();
        expect(await screen.findByText('SETTINGS_INDEXING_PENDING_ERROR')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'SETTINGS_REINDEX_ALL' })).toBeInTheDocument();
    });

    it('renders partial preferences without crashing', () => {
        renderWithoutBackend({} as IndexingPreferences);

        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_EXTRACT_METADATA' })
        ).not.toBeChecked();
        expect(screen.getByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS')).toBeInTheDocument();
    });
});
