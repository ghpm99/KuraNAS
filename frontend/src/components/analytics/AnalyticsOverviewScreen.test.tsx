import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import AnalyticsOverviewScreen from './AnalyticsOverviewScreen';

const mockNavigate = jest.fn();

jest.mock('react-router-dom', () => ({
    useNavigate: () => mockNavigate,
}));

jest.mock('@/components/analytics/AnalyticsIndexingHealth', () => ({
    __esModule: true,
    default: () => <div>indexing-health</div>,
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

jest.mock('@/components/analytics/AnalyticsDuplicatesPreview', () => ({
    __esModule: true,
    default: () => <div>duplicates-preview</div>,
}));

const mockStartReindex = jest.fn();

jest.mock('@/shared/hooks/useReindexJob', () => ({
    __esModule: true,
    default: () => ({
        start: mockStartReindex,
        isRunning: false,
        progress: 0,
        job: null,
        errorMessage: null,
    }),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const renderScreen = (queryClient = new QueryClient()) =>
    render(
        <QueryClientProvider client={queryClient}>
            <AnalyticsOverviewScreen />
        </QueryClientProvider>
    );

describe('AnalyticsOverviewScreen', () => {
    beforeEach(() => {
        mockNavigate.mockReset();
        mockStartReindex.mockReset();
    });

    it('delegates the storage indicators to their own block', () => {
        renderScreen();

        expect(screen.getByText('storage-indicators')).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_KPI_STORAGE')).not.toBeInTheDocument();
    });

    it('has no KPI card fed by an aggregate', () => {
        renderScreen();

        expect(screen.queryByText('ANALYTICS_KPI_HOT_FOLDERS')).not.toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_KPI_INDEX_STATUS')).not.toBeInTheDocument();
    });

    it('renders analytics sections', () => {
        renderScreen();

        expect(screen.getByText('usage-over-time-chart')).toBeInTheDocument();
        expect(screen.getByText('type-distribution')).toBeInTheDocument();
        expect(screen.getByText('top-folders')).toBeInTheDocument();
        expect(screen.getByText('hot-folders')).toBeInTheDocument();
        expect(screen.getByText('extension-distribution')).toBeInTheDocument();
        expect(screen.getByText('duplicates-summary')).toBeInTheDocument();
        expect(screen.getByText('duplicates-preview')).toBeInTheDocument();
        expect(screen.getByText('indexing-health')).toBeInTheDocument();
    });

    it('renders action buttons that navigate', () => {
        renderScreen();

        fireEvent.click(screen.getByText('ANALYTICS_ACTION_VIEW_RECENT'));
        expect(mockNavigate).toHaveBeenLastCalledWith('/files?filter=recent');

        expect(mockNavigate).toHaveBeenCalledTimes(1);
    });

    it('refresh button invalidates the analytics queries and does not start a reindex', () => {
        const queryClient = new QueryClient();
        const invalidateQueries = jest.spyOn(queryClient, 'invalidateQueries');
        renderScreen(queryClient);

        fireEvent.click(screen.getByText('ANALYTICS_REFRESH'));

        expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: ['analytics'] });
        expect(mockStartReindex).not.toHaveBeenCalled();
    });

    it('does not render a reindex button of its own', () => {
        renderScreen();

        expect(screen.queryByText('ANALYTICS_ACTION_REINDEX')).not.toBeInTheDocument();
    });
});
