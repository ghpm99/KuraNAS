import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsProcessingFailures from './AnalyticsProcessingFailures';

describe('AnalyticsProcessingFailures without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of an empty list', async () => {
        renderWithoutBackend(<AnalyticsProcessingFailures />);

        expect(
            await screen.findByRole('button', { name: /TRY_AGAIN|Tentar novamente/ })
        ).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_FAILURES_EMPTY')).not.toBeInTheDocument();
    });
});
