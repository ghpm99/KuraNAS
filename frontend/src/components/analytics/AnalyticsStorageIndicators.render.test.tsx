import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsStorageIndicators from './AnalyticsStorageIndicators';

describe('AnalyticsStorageIndicators without a backend', () => {
    it('renders its own error with retry instead of crashing or showing zeros', async () => {
        renderWithoutBackend(<AnalyticsStorageIndicators />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText('0 B / 0 B')).not.toBeInTheDocument();
    });
});
