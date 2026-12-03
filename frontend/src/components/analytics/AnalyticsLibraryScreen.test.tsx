import { render, screen } from '@testing-library/react';
import AnalyticsLibraryScreen from './AnalyticsLibraryScreen';

jest.mock('@/components/analytics/AnalyticsProcessingFailures', () => ({
    __esModule: true,
    default: () => <div>processing-failures</div>,
}));

jest.mock('@/components/analytics/AnalyticsLibraryMediaTable', () => ({
    __esModule: true,
    default: () => <div>library-media-table</div>,
}));

jest.mock('@/components/analytics/AnalyticsIndexingHealth', () => ({
    __esModule: true,
    default: () => <div>indexing-health</div>,
}));

jest.mock('@/components/analytics/AnalyticsProcessingQueue', () => ({
    __esModule: true,
    default: () => <div>processing-queue</div>,
}));

jest.mock('@/components/analytics/AnalyticsRecentFiles', () => ({
    __esModule: true,
    default: () => <div>recent-files</div>,
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

describe('AnalyticsLibraryScreen', () => {
    it('renders title and description', () => {
        render(<AnalyticsLibraryScreen />);

        expect(screen.getByText('ANALYTICS_LIBRARY_TITLE')).toBeInTheDocument();
        expect(screen.getByText('ANALYTICS_LIBRARY_DESCRIPTION')).toBeInTheDocument();
    });

    it('composes only self-fetching blocks', () => {
        render(<AnalyticsLibraryScreen />);

        expect(screen.getByText('library-media-table')).toBeInTheDocument();
        expect(screen.getByText('processing-failures')).toBeInTheDocument();
        expect(screen.getByText('processing-queue')).toBeInTheDocument();
        expect(screen.getByText('indexing-health')).toBeInTheDocument();
        expect(screen.getByText('recent-files')).toBeInTheDocument();
    });

    it('has no KPI card duplicating a block', () => {
        render(<AnalyticsLibraryScreen />);

        expect(screen.queryByText('ANALYTICS_INDEXED_FILES')).not.toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_PROCESSING_FAILURES')).not.toBeInTheDocument();
    });
});
