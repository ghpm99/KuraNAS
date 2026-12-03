import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsUsageOverTimeChart from './AnalyticsUsageOverTimeChart';

describe('AnalyticsUsageOverTimeChart without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of zeros', async () => {
        renderWithoutBackend(<AnalyticsUsageOverTimeChart />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
    });
});
