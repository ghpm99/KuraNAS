import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import {
    AnalyticsContext,
    type AnalyticsContextType,
} from '@/components/providers/analyticsProvider/analyticsContext';
import AnalyticsAIUsage from './AnalyticsAIUsage';

const analyticsContextValue: AnalyticsContextType = {
    period: '7d',
    data: null,
    loading: false,
    error: '',
    setPeriod: jest.fn(),
    refresh: jest.fn().mockResolvedValue(undefined),
};

describe('AnalyticsAIUsage without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of zeros', async () => {
        renderWithoutBackend(
            <AnalyticsContext.Provider value={analyticsContextValue}>
                <AnalyticsAIUsage />
            </AnalyticsContext.Provider>
        );

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText('0')).not.toBeInTheDocument();
    });
});
