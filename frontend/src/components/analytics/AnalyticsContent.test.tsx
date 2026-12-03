import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import AnalyticsContent from './AnalyticsContent';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, values?: Record<string, string>) =>
            values?.minutes ? `${key}:${values.minutes}` : key,
    }),
}));

jest.mock('@/components/analytics/AnalyticsStorageIndicators', () => ({
    __esModule: true,
    default: () => <div>storage-indicators</div>,
}));

jest.mock('@/components/analytics/AnalyticsTierIndicators', () => ({
    __esModule: true,
    default: () => <div>tier-indicators</div>,
}));

jest.mock('@/components/analytics/AnalyticsUsageOverTimeChart', () => ({
    __esModule: true,
    default: () => <div>usage-over-time-chart</div>,
}));

jest.mock('@/components/analytics/AnalyticsIndexingHealth', () => ({
    __esModule: true,
    default: () => <div>indexing-health</div>,
}));

jest.mock('@/components/analytics/AnalyticsAIUsage', () => ({
    __esModule: true,
    default: () => <div>ai-usage-block</div>,
}));

jest.mock('@/components/analytics/AnalyticsTrashIndicator', () => ({
    __esModule: true,
    default: () => <div>trash-indicator</div>,
}));

jest.mock('@/components/analytics/AnalyticsTypeDistribution', () => ({
    __esModule: true,
    default: () => <div>type-distribution</div>,
}));

jest.mock('@/components/analytics/AnalyticsTopFolders', () => ({
    __esModule: true,
    default: () => <div>top-folders</div>,
}));

jest.mock('@/components/analytics/AnalyticsHotFolders', () => ({
    __esModule: true,
    default: () => <div>hot-folders</div>,
}));

jest.mock('@/components/analytics/AnalyticsExtensionDistribution', () => ({
    __esModule: true,
    default: () => <div>extension-distribution</div>,
}));

jest.mock('@/components/analytics/AnalyticsLargestFiles', () => ({
    __esModule: true,
    default: () => <div>largest-files</div>,
}));

jest.mock('@/components/analytics/AnalyticsDuplicatesSummary', () => ({
    __esModule: true,
    default: () => <div>duplicates-summary</div>,
}));

jest.mock('@/components/analytics/AnalyticsProcessingFailures', () => ({
    __esModule: true,
    default: () => <div>processing-failures</div>,
}));

jest.mock('@/components/analytics/AnalyticsLibraryMediaTable', () => ({
    __esModule: true,
    default: () => <div>library-media-table</div>,
}));

jest.mock('@/components/analytics/AnalyticsProcessingQueue', () => ({
    __esModule: true,
    default: () => <div>processing-queue</div>,
}));

jest.mock('@/components/analytics/AnalyticsRecentFiles', () => ({
    __esModule: true,
    default: () => <div>recent-files</div>,
}));

jest.mock('@/components/analytics/AnalyticsDuplicatesPreview', () => ({
    __esModule: true,
    default: () => <div>duplicates-preview</div>,
}));

jest.mock('@/shared/hooks/useReindexJob', () => ({
    __esModule: true,
    default: () => ({
        start: jest.fn(),
        isRunning: false,
        progress: 0,
        job: null,
        errorMessage: null,
    }),
}));

jest.mock('@/components/hooks/useAnalyticsFormatters/useAnalyticsFormatters', () => ({
    useAnalyticsFormatters: () => ({
        formatBytes: (value: number) => `${value} B`,
        formatPercent: (value: number) => `${Math.round(value)}%`,
        formatDate: (value: string) => value || '-',
    }),
}));

describe('AnalyticsContent', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('renders the overview section by default', () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <MemoryRouter initialEntries={['/analytics']}>
                    <AnalyticsContent />
                </MemoryRouter>
            </QueryClientProvider>
        );

        expect(screen.getByText('ANALYTICS_OVERVIEW_TITLE')).toBeInTheDocument();
        expect(screen.getByText('usage-over-time-chart')).toBeInTheDocument();
        expect(screen.getByText('ANALYTICS_SECTION_LIBRARY')).toBeInTheDocument();
    });

    it('renders the library and indexing section for the library route', () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <MemoryRouter initialEntries={['/analytics/library']}>
                    <AnalyticsContent />
                </MemoryRouter>
            </QueryClientProvider>
        );

        expect(screen.getByText('ANALYTICS_LIBRARY_TITLE')).toBeInTheDocument();
        expect(screen.getByText('processing-queue')).toBeInTheDocument();
        expect(screen.getByText('recent-files')).toBeInTheDocument();
    });

    it.each([
        ['/analytics/largest', 'ANALYTICS_SECTION_LARGEST_DESCRIPTION'],
        ['/analytics/duplicates', 'ANALYTICS_SECTION_DUPLICATES_DESCRIPTION'],
    ])('renders the %s section with its own header and no period toolbar', (route, description) => {
        render(
            <QueryClientProvider
                client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
            >
                <MemoryRouter initialEntries={[route]}>
                    <AnalyticsContent />
                </MemoryRouter>
            </QueryClientProvider>
        );

        expect(screen.getByText(description)).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_PERIOD')).not.toBeInTheDocument();
    });
});
