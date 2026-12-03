import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsToolbar from './AnalyticsToolbar';

describe('AnalyticsToolbar without a backend', () => {
    it('mounts with the refresh action and no freshness label before any block has data', () => {
        renderWithoutBackend(<AnalyticsToolbar />);

        expect(screen.getByRole('button')).toBeInTheDocument();
        expect(screen.queryByText(/ANALYTICS_UPDATED_AGO/)).not.toBeInTheDocument();
    });
});
