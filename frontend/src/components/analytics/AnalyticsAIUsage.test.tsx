import { fireEvent, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import {
    AnalyticsContext,
    type AnalyticsContextType,
} from '@/components/providers/analyticsProvider/analyticsContext';
import AnalyticsAIUsage from './AnalyticsAIUsage';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));

const mockedGet = apiBase.get as jest.Mock;

const analyticsContextValue: AnalyticsContextType = {
    period: '30d',
    data: null,
    loading: false,
    error: '',
    setPeriod: jest.fn(),
    refresh: jest.fn().mockResolvedValue(undefined),
};

const withAnalyticsContext = (children: ReactNode) => (
    <AnalyticsContext.Provider value={analyticsContextValue}>{children}</AnalyticsContext.Provider>
);

const aiUsageResponse = {
    total: 12,
    success: 10,
    failure: 2,
    total_tokens: 3400,
    avg_latency_ms: 250,
    by_provider: [
        {
            name: 'ollama',
            total: 8,
            success: 7,
            failure: 1,
            total_tokens: 2000,
            avg_latency_ms: 120,
        },
        {
            name: 'openai',
            total: 4,
            success: 3,
            failure: 1,
            total_tokens: 1400,
            avg_latency_ms: 500,
        },
    ],
    by_function: [
        {
            name: 'image_classification',
            total: 9,
            success: 8,
            failure: 1,
            total_tokens: 0,
            avg_latency_ms: 90,
        },
        {
            name: 'brand_new_function',
            total: 3,
            success: 2,
            failure: 1,
            total_tokens: 3400,
            avg_latency_ms: 700,
        },
    ],
};

describe('AnalyticsAIUsage', () => {
    beforeEach(() => mockedGet.mockReset());

    it('sends the period and renders provider rows', async () => {
        mockedGet.mockResolvedValue({ data: aiUsageResponse });
        renderWithoutBackend(withAnalyticsContext(<AnalyticsAIUsage />));

        expect(await screen.findByText('ollama')).toBeInTheDocument();
        expect(screen.getByText('openai')).toBeInTheDocument();
        expect(screen.getAllByText('ANALYTICS_AI_USAGE_LATENCY_VALUE')).toHaveLength(4);
        expect(mockedGet).toHaveBeenCalledWith('/analytics/ai-usage', {
            params: { period: '30d' },
        });
    });

    it('shows translated function labels and never the raw identifier', async () => {
        mockedGet.mockResolvedValue({ data: aiUsageResponse });
        renderWithoutBackend(withAnalyticsContext(<AnalyticsAIUsage />));

        expect(
            await screen.findByText('ANALYTICS_AI_FUNCTION_IMAGE_CLASSIFICATION')
        ).toBeInTheDocument();
        expect(screen.queryByText('image_classification')).not.toBeInTheDocument();
    });

    it('falls back to the generic label for an unknown function', async () => {
        mockedGet.mockResolvedValue({ data: aiUsageResponse });
        renderWithoutBackend(withAnalyticsContext(<AnalyticsAIUsage />));

        expect(await screen.findByText('ANALYTICS_AI_FUNCTION_OTHER')).toBeInTheDocument();
        expect(screen.queryByText('brand_new_function')).not.toBeInTheDocument();
    });

    it('shows the empty state when there were no calls', async () => {
        mockedGet.mockResolvedValue({
            data: { ...aiUsageResponse, total: 0, by_provider: [], by_function: [] },
        });
        renderWithoutBackend(withAnalyticsContext(<AnalyticsAIUsage />));

        expect(await screen.findByText('ANALYTICS_AI_USAGE_EMPTY')).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_AI_USAGE_BY_PROVIDER')).not.toBeInTheDocument();
    });

    it('shows the server error and retries', async () => {
        mockedGet.mockRejectedValueOnce({ response: { data: { error: 'ai usage unavailable' } } });
        renderWithoutBackend(withAnalyticsContext(<AnalyticsAIUsage />));

        expect(await screen.findByText('ai usage unavailable')).toBeInTheDocument();
        mockedGet.mockResolvedValueOnce({ data: aiUsageResponse });
        fireEvent.click(screen.getByRole('button'));

        expect(await screen.findByText('ollama')).toBeInTheDocument();
        const aiUsageCalls = mockedGet.mock.calls.filter(([url]) => url === '/analytics/ai-usage');
        expect(aiUsageCalls).toHaveLength(2);
    });
});
